package main

import (
	"hash/fnv"
	"log"
	"net/http"
	"net/http/httputil"

	"github.com/aileron-projects/go-loadbalancer"
	"github.com/aileron-projects/go-loadbalancer/examples"
)

func main() {
	t1 := examples.NewProxyTarget(1, 1, true, "http://localhost:8081")
	t2 := examples.NewProxyTarget(2, 2, true, "http://localhost:8082")
	t3 := examples.NewProxyTarget(3, 2, true, "http://localhost:8083")
	t4 := examples.NewProxyTarget(4, 0, true, "http://localhost:8084")  // 0 weight
	t5 := examples.NewProxyTarget(5, 1, false, "http://localhost:8085") // inactive
	lb := loadbalancer.NewMaglev(t1, t2, t3, t4, t5)
	lb.WithMaxRetry(2)
	lb.WithMinimumTableSize(1024)

	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			hint := fnv.New64a()
			hint.Write([]byte(r.In.Header.Get("X-Hash-Key")))
			t, found := lb.Get(hint.Sum64())
			if !found {
				log.Println("proxy target not found")
				panic(http.ErrAbortHandler)
			}
			u := r.In.URL.Clone()
			u.Scheme = t.URL().Scheme
			u.Host = t.URL().Host
			r.SetURL(u)
			log.Println("proxy to", t.String(), u.Host)
		},
	}

	err := http.ListenAndServe(":8080", proxy)
	if err != nil && err != http.ErrServerClosed {
		panic(err)
	}
}
