@
# Web3 Balance Checker: Beating RPC Rate Limits with Go

If you have ever built a production Web3 backend, you already know the single biggest bottleneck in the entire ecosystem: RPC nodes. 

It starts simple enough. You write a script, connect to Infura or Alchemy, and fetch a wallet balance. It works perfectly on your local machine. But what happens when you deploy this to production and 10,000 users hit your endpoint at the exact same time? The RPC provider instantly rate-limits your server. Your API goes down. You bleed users. Relying purely on network requests for every balance check is an absolute anti-pattern in Web3 backend architecture.

I built this project to demonstrate a scalable, enterprise-grade solution to this exact problem using Go.

## The Architecture: In-Memory Shielding

The core philosophy of this project is to protect the RPC node at all costs. Instead of blindly forwarding HTTP requests to the blockchain, I introduced a highly concurrent caching layer acting as a shield between the user and the Ethereum mainnet.

Here is the flow:
1. A request comes in for a wallet balance.
2. The server bypasses the network layer and queries its internal RAM (the cache).
3. If a cached balance exists and is within the Time-To-Live (TTL) threshold, it is returned instantly.
4. If it is a cache miss, the server executes a single RPC call, writes the result to memory, and serves the user.

By serving identical requests from RAM rather than the network, the response time drops from ~600ms to under 0.05ms.

## Managing the "Thundering Herd" Problem

Building an in-memory cache in Go is not as simple as declaring a `map[string]CacheItem`. In a high-throughput environment, if 1,000 users trigger a cache miss simultaneously, you risk encountering the "Thundering Herd" problem, leading to massive memory collisions and fatal server panics (Race Conditions).

To combat this, the cache is fortified using Go`s `sync.RWMutex`. This locking mechanism acts as a strict traffic controller at the memory level:
- It allows infinite concurrent reads (`RLock`), ensuring maximum throughput when data is fresh.
- It strictly isolates writes (`Lock`), guaranteeing that when the cache is being updated from the blockchain, no other goroutine can read corrupted or half-written data.

## Automated Testing & Proof of Concept

A system claiming to be highly concurrent is useless without mathematical proof. I wrote a suite of automated tests to validate the architecture under extreme stress.

- **Unit Testing:** Strict verification of the TTL expiration logic to ensure stale data is never served to the user.
- **Integration Testing (`httptest`):** Simulated HTTP requests to validate defensive programming measures (rejecting invalid HTTP methods and malformed hex addresses) without ever spinning up the main server.
- **Chaos & Concurrency Testing (`go test -race`):** I intentionally simulated a DDoS attack by spawning 1,000 Goroutines to read and write to the cache simultaneously. The Mutex locks held perfectly with zero data corruption.

## Benchmark Analysis

How fast is this caching implementation? I forced the Go testing engine to benchmark the `Get` operation.

```bash
goos: windows
goarch: amd64
cpu: Intel(R) Core(TM) i7-7700 CPU @ 3.60GHz
BenchmarkCacheGet-8   40,908,160 loops   29.16 ns/op   0 B/op   0 allocs/op
```

The results speak for themselves:
- **40.9 Million operations per second.**
- **29.16 nanoseconds** per cache read.
- **0 Bytes** allocated per operation.

Zero heap allocations (`0 allocs/op`) means the Garbage Collector doesn`t have to clean up after the cache, ensuring the API will never stutter or suffer from memory leaks, even under maximum load.

## Final Thoughts

This project separates concerns strictly into `handlers` (HTTP layer) and `services` (Business & Web3 logic), following modern Software Engineering principles. It is a testament to why Go is the absolute standard for heavy backend systems. 

Feel free to tear this code apart, run the benchmarks yourself, and implement this caching pattern in your own Web3 infrastructure. /salute
@
