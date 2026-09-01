<!-- markdownlint-disable MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-loadbalancer?sort=semver)](https://github.com/aileron-projects/go-loadbalancer/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-loadbalancer.svg)](https://pkg.go.dev/github.com/aileron-projects/go-loadbalancer)
[![DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/aileron-projects/go-loadbalancer)
[![Test](https://github.com/aileron-projects/go-loadbalancer/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-loadbalancer/actions/workflows/test.yaml)

[![Insights](https://badgen.net/badge/Insights/open%2Fsource%2Finsights/cyan)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-loadbalancer)
[![Insights](https://badgen.net/badge/Insights/OSS%2FInsight/orange)](https://ossinsight.io/analyze/aileron-projects/go-loadbalancer)

</div>

# go-loadbalancer

**Fast and robust load balancers for Go.**

## Features

- General pourpose load balancers
- Support various algorithms
- Stable and safe
- Fast

**Supported algorithms:**

- Weight: the algorithm supports weighted targets
- Health: the algorithm consider targets' active/inactive status
- Hash-based: the algorithm is hash-based

| Algorithm          | Weight | Health | Hash-based | Consistent hash | Complexity |
| :----------------- | :----: | :----: | :--------: | :-------------: | :--------: |
| Priority           |  Yes   |  Yes   |    No      |     --          |   O(n)     |
| Random             |  No    |  Yes   |    No      |     --          |   O(1)     |
| WeightedRandom     |  Yes   |  Yes   |    No      |     --          |   O(n)     |
| BasicRoundRobin    |  Yes   |  Yes   |    No      |     --          |   O(1)     |
| RoundRobin         |  Yes   |  Yes   |    No      |     --          |   O(n)     |
| RendezvousHash     |  Yes   |  Yes   |    Yes     |    Yes          |   O(n)     |
| JumpHash           |  No    |  Yes   |    Yes     |    Yes          |   O(1)     |
| DirectHash         |  Yes   |  Yes   |    Yes     |    No           |   O(1)     |
| WeightedDirectHash |  Yes   |  Yes   |    Yes     |    No           |   O(n)     |
| RingHash           |  Yes   |  Yes   |    Yes     |    Yes          | O(log(n))  |
| Maglev             |  Yes   |  Yes   |    Yes     |    Yes          |   O(1)     |

- `Priority`: priority based, or weight based load balancer.
- `Random`: random load balancer.
- `RandomW`: weighted random load balancer.
- `BasicRoundRobin`: basic round robin load balancer.
- `RoundRobin`: smooth round robin load balancer.
- `RendezvousHash`: rendezvous hash load balancer.
- `JumpHash`: jump hash load balancer.
- `DirectHash`: direct hash load balancer.
- `DirectHashW`: weighted direct hash load balancer.
- `RingHash`: ring hash load balancer.
- `Maglev`: maglev hash load balancer.

## Usages

### Basic usage

RoundRobin is used here.
Other load balancers can be used in the same way.

See also [examples/roundrobin/](./examples/roundrobin/).

```go
// Create targets.
t1 := examples.NewTarget(1, 1, true) // id:1, weight:1, active:true
t2 := examples.NewTarget(2, 2, true) // id:2, weight:2, active:true
t3 := examples.NewTarget(3, 2, true) // id:3, weight:2, active:true

// Create new RoundRobin loadbalancer with targets.
lb := loadbalancer.NewRoundRobin(t1, t2)

// Add new target.
lb.Add(t3)

// Remove target with id.
lb.Remove(t3.ID())

// Get target.
target, found := lb.Get(0) // Arg 0 is not used in roundrobin.
```

### Loadbalancer for http proxy

We use RoundRobin here.
Other load balancers can be used in the same way.

See also [examples/roundrobin-proxy/](./examples/roundrobin-proxy/).

```go
t1 := examples.NewProxyTarget(1, 1, true, "http://localhost:8081")  // id:1, weight:1, active:true
t2 := examples.NewProxyTarget(2, 2, true, "http://localhost:8082")  // id:2, weight:2, active:true
t3 := examples.NewProxyTarget(3, 2, true, "http://localhost:8083")  // id:3, weight:2, active:true
t4 := examples.NewProxyTarget(4, 0, true, "http://localhost:8084")  // 0 weight
t5 := examples.NewProxyTarget(5, 1, false, "http://localhost:8085") // inactive


// Create new loadbalancer with targets.
lb := loadbalancer.NewRoundRobin(t1, t2, t3, t4, t5)

// Create proxy.
proxy := &httputil.ReverseProxy{
  Rewrite: func(r *httputil.ProxyRequest) {
    t, found := lb.Get(0) // Get next target.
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

// Run the proxy.
err := http.ListenAndServe(":8080", proxy)
if err != nil && err != http.ErrServerClosed {
  panic(err)
}
```

## Docs & Examples

- GoDoc: <https://pkg.go.dev/github.com/aileron-projects/go-loadbalancer>
- Examples:
  - [example_test.go](./example_test.go)
  - Priority loadbalancer:
    - [examples/priority/](./examples/priority/)
    - [examples/priority-proxy/](./examples/priority-proxy/)
  - Random loadbalancer:
    - [examples/random/](./examples/random/)
    - [examples/random-proxy/](./examples/random-proxy/)
  - Weighted Random loadbalancer:
    - [examples/random-weighted/](./examples/random-weighted/)
    - [examples/random-weighted-proxy/](./examples/random-weighted-proxy/)
  - Basic RoundRobin loadbalancer:
    - [examples/roundrobin-basic/](./examples/roundrobin-basic/)
    - [examples/roundrobin-basic-proxy/](./examples/roundrobin-basic-proxy/)
  - RoundRobin loadbalancer:
    - [examples/roundrobin/](./examples/roundrobin/)
    - [examples/roundrobin-proxy/](./examples/roundrobin-proxy/)
- RendezvousHash loadbalancer:
  - [examples/rendezvous/](./examples/rendezvous/)
  - [examples/rendezvous-proxy/](./examples/rendezvous-proxy/)
- JumpHash loadbalancer:
  - [examples/jump/](./examples/jump/)
  - [examples/jump-proxy/](./examples/jump-proxy/)
- DirectHash loadbalancer:
  - [examples/direct/](./examples/direct/)
  - [examples/direct-proxy/](./examples/direct-proxy/)
- Weighted DirectHash loadbalancer:
  - [examples/direct-weighted/](./examples/direct-weighted/)
  - [examples/direct-weighted-proxy/](./examples/direct-weighted-proxy/)
- RingHash loadbalancer:
  - [examples/ring/](./examples/ring/)
  - [examples/ring-proxy/](./examples/ring-proxy/)
- Maglev loadbalancer:
  - [examples/maglev/](./examples/maglev/)
  - [examples/maglev-proxy/](./examples/maglev-proxy/)

## Benchmarks

See [benchmark_test.go](./benchmark_test.go).

**100 targets:**

```txt
BenchmarkPriority-8           2568870     636.20 ns/op   0 B/op   0 allocs/op
BenchmarkRandom-8            49832438      30.25 ns/op   0 B/op   0 allocs/op
BenchmarkRandomW-8             312236    3655.00 ns/op   0 B/op   0 allocs/op
BenchmarkBasicRoundRobin-8   35078384      39.40 ns/op   0 B/op   0 allocs/op
BenchmarkRoundRobin-8         2222901     510.10 ns/op   0 B/op   0 allocs/op
BenchmarkRendezvousHash-8      687146    1901.00 ns/op   0 B/op   0 allocs/op
BenchmarkJumpHash-8          22861758      54.64 ns/op   0 B/op   0 allocs/op
BenchmarkDirectHash-8        72653737      20.35 ns/op   0 B/op   0 allocs/op
BenchmarkDirectHashW-8         722329    1823.00 ns/op   0 B/op   0 allocs/op
BenchmarkRingHash-8          20953122      69.38 ns/op   0 B/op   0 allocs/op
BenchmarkMaglev-8            71862310      18.04 ns/op   0 B/op   0 allocs/op
```

**10,000 targets:**

```txt
BenchmarkPriority-8             16574    74330.00 ns/op   0 B/op   0 allocs/op
BenchmarkRandom-8            23409380       47.17 ns/op   0 B/op   0 allocs/op
BenchmarkRandomW-8               4220   272044.00 ns/op   0 B/op   0 allocs/op
BenchmarkBasicRoundRobin-8   35659839       34.21 ns/op   0 B/op   0 allocs/op
BenchmarkRoundRobin-8           27069    44584.00 ns/op   0 B/op   0 allocs/op
BenchmarkRendezvousHash-8        7923   183715.00 ns/op   0 B/op   0 allocs/op
BenchmarkJumpHash-8          16162225       84.00 ns/op   0 B/op   0 allocs/op
BenchmarkDirectHash-8        57095277       20.78 ns/op   0 B/op   0 allocs/op
BenchmarkDirectHashW-8           6546   161088.00 ns/op   0 B/op   0 allocs/op
BenchmarkRingHash-8           9070880      133.00 ns/op   0 B/op   0 allocs/op
BenchmarkMaglev-8            56946526       21.97 ns/op   0 B/op   0 allocs/op
```

## References
