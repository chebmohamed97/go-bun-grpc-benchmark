# gRPC Compute Benchmark

This repository compares three implementations of the same gRPC `Compute.Square`
RPC:

- Go server: `grpc-server-go/`
- TypeScript server run by Node.js: `grpc-server-ts/`
- TypeScript server run by Bun's JIT runtime: `grpc-server-ts/`
- TypeScript server compiled ahead of time by Bun 1.5.0: `grpc-server-ts/dist/grpc-server-ts`

The RPC accepts an `int64` and returns its square. The shared contract is
defined in `proto/compute.proto`. Each server also exposes the standard gRPC
health service.

## Results and conclusions

The Go server delivered the highest throughput on both machines and scaled
best as concurrency increased. Bun's JIT runtime was consistently faster than
the Bun AOT executable, while the AOT executable used substantially less
memory on the Intel machine (about 51 MiB RSS versus about 106–109 MiB for
JIT). The JIT runtime reached roughly 24–43% of Go's throughput on the Intel
machine and 28–68% on the Ryzen machine, depending on worker count.

The Intel machine produced lower throughput than the Ryzen machine, as
expected from the different hardware and runtime conditions. On the Intel
machine, Go used about 18 MiB RSS and Bun AOT about 51 MiB, but CPU usage was
higher for Go at peak concurrency. These results indicate that Go is the best
choice here for maximum gRPC throughput, while Bun AOT may be useful when
reducing Bun's memory footprint matters more than throughput. The benchmarks
are machine-specific and should be rerun on the intended deployment hardware.

## Benchmark results — AMD Ryzen 5 7500F

The following tests were run locally on 2026-12-20:

- Linux 6.18.58.1-microsoft-standard-WSL2, x86_64
- AMD Ryzen 5 7500F, 12 visible CPUs
- Go 1.27.5
- Bun 1.5.0
- Node.js 22.6 or later
- 10 workers for 5 seconds
- 50 workers for 10 seconds
- 100 workers for 10 seconds

The load tester verifies that `Square(7)` returns `49`. It reports only
successful requests as throughput. CPU and memory values below are for the
server process: CPU is the sampled average and peak percentage, and memory is
peak resident set size (RSS).

| Server | Workers | Duration | Requests | Failed | Requests/second | Avg CPU % | Peak CPU % | Peak RSS (KiB) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Go | 10 | 5s | 155,152 | 0 | 31,030.21 | — | — | — |
| Bun 1.5.0 without AOT | 10 | 5s | 106,162 | 0 | 21,232.14 | — | — | — |
| Bun 1.5.0 with AOT | 10 | 5s | 60,416 | 0 | 12,082.93 | — | — | — |
| Go | 50 | 10s | 788,493 | 0 | 78,848.37 | — | — | — |
| Bun 1.5.0 without AOT | 50 | 10s | 235,802 | 0 | 23,579.94 | — | — | — |
| Bun 1.5.0 with AOT | 50 | 10s | 123,712 | 0 | 12,370.91 | — | — | — |
| Go | 100 | 10s | 1,002,513 | 1 | 100,250.07 | 208.30 | 265.00 | 18,168 |
| Bun 1.5.0 without AOT | 100 | 10s | 281,508 | 0 | 28,150.42 | 85.27 | 100.00 | 100,240 |
| Bun 1.5.0 with AOT | 100 | 10s | 151,756 | 0 | 15,175.41 | 71.54 | 90.60 | 49,340 |

In this environment, Bun without AOT reached 68.4% of Go throughput with
10 workers and 29.9% with 50 workers. Bun with AOT reached 38.9% and 15.7%
of Go throughput for the same scenarios.

The AOT executable was slower than Bun's source-runtime JIT in both tests.
Bun 1.5.0 describes AOT compilation as experimental and targets startup and
memory improvements; it does not make `@grpc/grpc-js` a native gRPC
implementation. Results vary by CPU, load, and runtime conditions, so run
the benchmark on the target machine before drawing production conclusions.

## Benchmark results — Intel Core i7-6700HQ

The following tests were run locally on 2026-12-20:

- Ubuntu Linux 7.0.0-48-generic, x86_64
- Intel Core i7-6700HQ @ 2.60 GHz, 8 visible CPUs
- Go 1.27.5
- Bun 1.5.0
- 10, 50, and 100 workers for 10 seconds each

The load tester verifies that `Square(7)` returns `49`. It reports only
successful requests as throughput. CPU and memory values below are for the
server process: CPU is the sampled average and peak percentage, and memory is
peak resident set size (RSS).

| Server | Workers | Duration | Requests | Failed | Requests/second | Avg CPU % | Peak CPU % | Peak RSS (KiB) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Go | 10 | 10s | 337,404 | 0 | 33,740.29 | 159.09 | 203.00 | 17,948 |
| Bun 1.5.0 without AOT | 10 | 10s | 144,023 | 0 | 14,401.44 | 99.86 | 113.00 | 107,900 |
| Bun 1.5.0 with AOT | 10 | 10s | 81,953 | 0 | 8,195.21 | 72.43 | 90.60 | 51,036 |
| Go | 50 | 10s | 573,707 | 0 | 57,370.19 | 201.45 | 258.00 | 18,544 |
| Bun 1.5.0 without AOT | 50 | 10s | 146,661 | 0 | 14,665.82 | 100.32 | 114.00 | 106,432 |
| Bun 1.5.0 with AOT | 50 | 10s | 83,365 | 0 | 8,336.41 | 72.38 | 90.50 | 51,008 |
| Go | 100 | 10s | 613,069 | 0 | 61,305.18 | 208.48 | 264.00 | 18,340 |
| Bun 1.5.0 without AOT | 100 | 10s | 148,660 | 0 | 14,865.71 | 101.21 | 114.00 | 108,872 |
| Bun 1.5.0 with AOT | 100 | 10s | 82,717 | 0 | 8,271.56 | 72.95 | 90.60 | 51,328 |
| Node.js 26.15.1 | 10 | 10s | 103,428 | 0 | 10,342.08 | 93.49 | 107.00 | 212,284 |
| Node.js 26.15.1 | 50 | 10s | 143,105 | 0 | 14,309.85 | 97.49 | 111.00 | 218,980 |
| Node.js 26.15.1 | 100 | 10s | 149,850 | 0 | 14,984.54 | 100.08 | 114.00 | 222,636 |

In this environment, Bun without AOT reached 42.7%, 25.6%, and 24.2% of Go
throughput with 10, 50, and 100 workers, respectively. Bun with AOT reached
24.3%, 14.5%, and 13.5% for the same scenarios.
Node.js reached 30.6%, 24.9%, and 24.4% of Go throughput for the same worker
counts. Compared with Bun JIT, Node.js throughput was 28.2% lower at 10
workers, 2.4% lower at 50, and 0.8% higher at 100. Node.js used about twice
Bun JIT's peak RSS at each worker count (212–223 MiB versus 105–106 MiB), with
slightly lower average CPU usage. Compared with Bun AOT, Node.js was 26% to
81% faster, while using about 4.2 times more peak RSS. Go remained 3.3 to 4.1
times faster than Node.js and used about one twelfth its peak RSS. The Node.js
server used the same TypeScript source and `@grpc/grpc-js` implementation as
the Bun runs. Node.js CPU and memory figures were sampled with
`scripts/benchmark-resources.sh` during these runs.

The AOT executable was slower than Bun's source-runtime JIT at all three worker
counts.
Bun 1.5.0 describes AOT compilation as experimental and targets startup and
memory improvements; it does not make `@grpc/grpc-js` a native gRPC
implementation. Results vary by CPU, load, and runtime conditions, so run
the benchmark on the target machine before drawing production conclusions.

## Run the benchmark

Only one server should listen on port 50051 at a time.

To record server CPU and memory while running a load test, use
`scripts/benchmark-resources.sh`. It prints average and peak CPU usage plus
peak resident memory (RSS) after the throughput result. The script requires
`ps` and a working Go toolchain. Set `LOAD_TESTER` to a prebuilt load-tester
binary when Go is not available:

Build the Go server binary first when using the resource-sampling command:

```bash
go build -o grpc-server-go/dist ./grpc-server-go
```

```bash
WORKERS=100 DURATION=10s ./scripts/benchmark-resources.sh -- ./grpc-server-go/dist

LOAD_TESTER=./grpc-load/grpc-load WORKERS=100 DURATION=10s \
  ./scripts/benchmark-resources.sh -- ./grpc-server-go/dist
```

For Bun, pass the desired server command instead:

```bash
WORKERS=100 DURATION=10s ./scripts/benchmark-resources.sh -- ./grpc-server-ts/dist/grpc-server-ts
```

### Prerequisites

- Go 1.27 or later
- Bun 1.5.0

From the repository root:

```bash
go mod download
cd grpc-server-ts
bun install
bun run typecheck
cd ..
go test ./...
```

### Run the Go server

In terminal 1:

```bash
go run ./grpc-server-go
```

In terminal 2:

```bash
go run ./grpc-load -workers=10 -duration=10s
go run ./grpc-load -workers=50 -duration=10s
go run ./grpc-load -workers=100 -duration=10s
```

Stop the Go server with Ctrl+C before starting another server.

### Run Bun without AOT

In terminal 1:

```bash
cd grpc-server-ts
bun run start
```

In terminal 2, from the repository root:

```bash
go run ./grpc-load -workers=10 -duration=10s
go run ./grpc-load -workers=50 -duration=10s
go run ./grpc-load -workers=100 -duration=10s
```

Stop the Bun server with Ctrl+C before starting another server.

### Run Node.js

Node.js 22.6 or later is required for native TypeScript type stripping. In terminal 1:

```bash
cd grpc-server-ts
GRPC_ADDR=0.0.0.0:50051 node --experimental-strip-types src/server.ts
```

In terminal 2, run the same Go load tester commands shown above. Stop the Node.js
server with Ctrl+C before starting another server. The Node.js and Bun runs use
the same TypeScript implementation and gRPC library, so this compares runtimes.

### Run Bun with AOT

Build the standalone executable from the repository root:

```bash
cd grpc-server-ts
bun run compile
```

Run it in terminal 1:

```bash
./dist/grpc-server-ts
```

In terminal 2, from the repository root:

```bash
go run ./grpc-load -workers=10 -duration=10s
go run ./grpc-load -workers=50 -duration=10s
go run ./grpc-load -workers=100 -duration=10s
```

The AOT build embeds `proto/compute.proto`, so the executable does not need
the source proto file at runtime.

### Load-test options

The load tester accepts bounded options:

```bash
go run ./grpc-load -workers=50 -duration=10s
```

- `-workers`: concurrent request workers, from 1 to 100
- `-duration`: test duration, from 1 second to 1 minute

The load tester exits with a non-zero status if any RPC fails or returns an
unexpected result.
