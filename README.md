# circuit-breaker

A minimal circuit breaker implementation in Go, written to accompany a blog article.

## What it does

Wraps a function call and tracks failures. After a configurable number of
consecutive failures, the circuit "opens" and short-circuits further calls
with `ErrCircuitOpen` until a timeout elapses, at which point it moves to a
half-open state and allows one more attempt through.

States: `Closed` -> `Open` -> `HalfOpen` -> `Closed`

## Usage

```go
cb := circuitbreaker.New(3, 2*time.Second) // trip after 3 failures, stay open 2s

err := cb.Execute(func() error {
    return callExternalService()
})
```

See [`cmd/usage.go`](cmd/usage.go) for a runnable example:

```bash
go run ./cmd
```

## License

MIT
