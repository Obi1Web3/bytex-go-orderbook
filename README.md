# Bytex Go Matching Engine (`bytex-go-orderbook`)

A deterministic, fixed-point (`int64`) price-time priority limit order book and REST matching gateway written in pure Go standard library for the **Bytex Open-Source Trading Engine Hackathon**.

## Benchmark Proof (`Intel Core i7-3520M @ 2.90GHz`)

- **Throughput:** `32.99 ns/op` (~30.3M order matches/sec)
- **Memory Footprint:** `0 B/op` | `0 allocs/op`
- **Dependencies:** Zero external packages (`go test -v -bench=. -benchmem ./engine`)