<!-- markdownlint-disable MD033 MD041 -->

<div align="center">

[![Release](https://img.shields.io/github/v/release/aileron-projects/go-loadbalancer?sort=semver)](https://github.com/aileron-projects/go-loadbalancer/releases)
[![Reference](https://pkg.go.dev/badge/github.com/aileron-projects/go-loadbalancer.svg)](https://pkg.go.dev/github.com/aileron-projects/go-loadbalancer)
[![Test](https://github.com/aileron-projects/go-loadbalancer/actions/workflows/test.yaml/badge.svg)](https://github.com/aileron-projects/go-loadbalancer/actions/workflows/test.yaml)
[![Wiki](https://img.shields.io/badge/-DeepWiki-grey?logo=github)](https://deepwiki.com/aileron-projects/go-loadbalancer)
[![Insights](https://img.shields.io/badge/-OSS%20Insights-grey?logo=github)](https://deps.dev/go/github.com%2Faileron-projects%2Fgo-loadbalancer)

</div>

# go-loadbalancer

**Fast and robust load balancers for Go.**

- **Generic**: works with any type that implements the small `Target` interface.
- **Many algorithms**: round robin, random, priority and 6 hash-based algorithms.
- **Concurrency safe**: `Add`, `Remove` and `Get` can be called concurrently.
- **Zero allocation**: `Get` does not allocate memory.
- **No dependencies**: only the Go standard library (except for tests).

## Installation

```sh
go get github.com/aileron-projects/go-loadbalancer
```

## Quick start

Implement the `Target` interface for your backends.

```go
type Target interface {
  ID() uint64     // Unique ID. Used as the key by hash-based load balancers.
  Active() bool   // Inactive targets are skipped.
  Weight() uint16 // Weight or priority. Targets with weight 0 are skipped.
}
```

Then create a load balancer and call `Get`.

```go
lb := loadbalancer.NewRoundRobin(t1, t2) // Create with targets.
lb.Add(t3)                               // Add targets.
lb.Remove(t3.ID())                       // Remove a target by ID.

t, found := lb.Get(0) // Get the next target.
if !found {
  // No active target is available.
}
```

All load balancers share the same [LoadBalancer](https://pkg.go.dev/github.com/aileron-projects/go-loadbalancer#LoadBalancer) interface,
so switching the algorithm only requires changing the constructor.

The argument of `Get(hint uint64)` is a hint for hash-based load balancers
(e.g. a hash of the client IP or session ID). Non hash-based load balancers ignore it.

```go
lb := loadbalancer.NewMaglev(t1, t2, t3)
t, found := lb.Get(hashOf(clientIP)) // Same hint returns the same target.
```

For use with `httputil.ReverseProxy`, see [examples/roundrobin-proxy/](./examples/roundrobin-proxy/).

## Algorithms

| Constructor            | Algorithm                       | Weight | Hash-based | Consistent | Complexity |
| :--------------------- | :------------------------------ | :----: | :--------: | :--------: | :--------: |
| `NewPriority`          | Highest priority (weight) first |  Yes   |     No     |     -      |    O(n)    |
| `NewRandom`            | Random                          |   No   |     No     |     -      |    O(1)    |
| `NewRandomW`           | Weighted random                 |  Yes   |     No     |     -      |    O(n)    |
| `NewBasicRoundRobin`   | Round robin                     |  Yes   |     No     |     -      |    O(1)    |
| `NewRoundRobin`        | Smooth weighted round robin     |  Yes   |     No     |     -      |    O(n)    |
| `NewRendezvousHash`    | Rendezvous hash (HRW)           |  Yes   |    Yes     |    Yes     |    O(n)    |
| `NewJumpHash`          | Jump consistent hash            |   No   |    Yes     |    Yes     |    O(1)    |
| `NewDirectHash`        | Direct hash (modulo)            |  Yes   |    Yes     |     No     |    O(1)    |
| `NewDirectHashW`       | Weighted direct hash            |  Yes   |    Yes     |     No     |    O(n)    |
| `NewRingHash`          | Ring hash                       |  Yes   |    Yes     |    Yes     | O(log(n))  |
| `NewMaglev`            | Maglev hash                     |  Yes   |    Yes     |    Yes     |    O(1)    |

All algorithms skip inactive targets.
`RingHash` and `Maglev` build their lookup table on `Add`/`Remove`, so weight changes are not reflected until then.
Some load balancers have tuning options such as `WithMaxRetry`.
See [GoDoc](https://pkg.go.dev/github.com/aileron-projects/go-loadbalancer) for details and references of each algorithm.

## Examples

Runnable examples for every algorithm are in [examples/](./examples/) and [example_test.go](./example_test.go).
Each algorithm has a basic example (`examples/<name>/`) and an HTTP reverse proxy example (`examples/<name>-proxy/`).

```sh
go run ./examples/roundrobin/
go run ./examples/roundrobin-proxy/  # Then access http://localhost:8080
```

## Benchmarks

Results of `Get` with 100 and 10,000 targets. All results are `0 B/op, 0 allocs/op`.
Numbers depend on the environment. Run them yourself with:

```sh
go test -bench . -benchmem
```

| Load balancer   | 100 targets (ns/op) | 10,000 targets (ns/op) |
| :-------------- | ------------------: | ---------------------: |
| Priority        |                 636 |                 74,330 |
| Random          |                  30 |                     47 |
| RandomW         |               3,655 |                272,044 |
| BasicRoundRobin |                  39 |                     34 |
| RoundRobin      |                 510 |                 44,584 |
| RendezvousHash  |               1,901 |                183,715 |
| JumpHash        |                  55 |                     84 |
| DirectHash      |                  20 |                     21 |
| DirectHashW     |               1,823 |                161,088 |
| RingHash        |                  69 |                    133 |
| Maglev          |                  18 |                     22 |

## License

[Apache License 2.0](./LICENSE)
