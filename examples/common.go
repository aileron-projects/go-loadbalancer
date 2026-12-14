package examples

import (
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
)

func NewTarget(id uint64, weight uint16, active bool) *Target {
	return &Target{
		id:     id,
		weight: weight,
		active: active,
	}
}

func NewProxyTarget(id uint64, weight uint16, active bool, uri string) *Target {
	u, err := url.Parse(uri)
	if err != nil {
		panic(err)
	}
	t := &Target{
		id:     id,
		weight: weight,
		active: active,
		uri:    u,
	}
	go func() {
		_, port, err := net.SplitHostPort(u.Host)
		if err != nil {
			panic(err)
		}
		addr := ":" + port
		log.Println("listen and serve:", "`"+addr+"`")
		err = http.ListenAndServe(addr, t)
		if err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()
	return t
}

type Target struct {
	id     uint64
	weight uint16
	active bool
	uri    *url.URL
}

func (t *Target) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_, _ = w.Write([]byte("target: " + strconv.FormatUint(t.id, 10)))
}

func (t *Target) String() string {
	return "target-" + strconv.FormatUint(t.id, 10)
}

func (t *Target) ID() uint64 {
	return t.id
}

func (t *Target) Weight() uint16 {
	return t.weight
}

func (t *Target) Active() bool {
	return t.active
}

func (t *Target) URL() *url.URL {
	return t.uri
}
