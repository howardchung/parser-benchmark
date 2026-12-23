# odota-parser-go (`dotabuff/manta`)

A Go implementation of [`odota/parser`](https://github.com/odota/parser) using [`dotabuff/manta`](https://github.com/dotabuff/manta) instead of `skadistats/clarity`, producing 100% event-parity NDJSON output.

## Quickstart

```bash
# Run unit tests
go test -v ./pkg/parser/...

# Build binary
go build -o bin/odota-parser ./cmd/odota-parser

# Parse a replay to NDJSON (auto-detects raw .dem, .dem.bz2, or .dem.zst)
./bin/odota-parser -file match.dem -out match.ndjson -stats

# Run as HTTP parse server (POST / with raw replay body)
./bin/odota-parser -serve -port 5601 -mode stream
curl --data-binary @match.dem http://127.0.0.1:5601/ > match.ndjson
```

## Go Microbenchmarks

```bash
BENCH_REPLAY=/path/to/match.dem go test -run=^$ -bench=. -benchmem ./pkg/parser
```

## Head-to-Head Benchmark Summary (2 vCPU x86_64 Linux)

| Replay | Go Manta (Stream) | Java Clarity (Filtered) | Java Clarity (Full) | Output Parity |
| --- | ---: | ---: | ---: | ---: |
| Match `6492864631` (24.24 MiB, Build 5227) | **1,068.4 ms** (22.68 MB/s) | 1,926.5 ms (12.58 MB/s) | 1,983.0 ms (12.22 MB/s) | **56/56 types (83,125 events)** |
| Match `8552595443` (67.08 MiB, Build 6601) | **3,528.6 ms** (19.01 MB/s) | 4,289.3 ms (15.64 MB/s) | 4,521.8 ms (14.84 MB/s) | **56/56 types (160,267 events)** |
| Server Startup | **56.1 ms** | 658.2 ms | 556.5 ms | — |
| Peak RSS (`VmHWM`) | **273.6 MB** | 535.9 MB | 575.5 MB | — |
