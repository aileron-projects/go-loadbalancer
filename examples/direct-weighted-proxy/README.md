# Weighted DirectHash proxy example

This example shows how to use Weighted DirectHash loadbalancer for http proxy loadbalancing.

## Run example

```sh
go run ./main.go
```

## Send requests

The example uses `X-Hash-Key` header to determine proxy target.

```sh
curl -H "X-Hash-Key: foo" http://localhost:8080
```

Example output:

```sh
$ curl -H "X-Hash-Key: foo" http://localhost:8080
target: 3

$ curl -H "X-Hash-Key: bar" http://localhost:8080
target: 3

$ curl -H "X-Hash-Key: baz" http://localhost:8080
target: 1
```
