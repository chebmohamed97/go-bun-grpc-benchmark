package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	computeapi "go-bun-grpc-benchmark/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Configure how many requests run concurrently and how long the test lasts.
	workers := flag.Int("workers", 10, "number of concurrent request workers (1-100)")
	duration := flag.Duration("duration", 10*time.Second, "test duration (1s-60s)")
	flag.Parse()

	// Keep test settings bounded to prevent an accidental unreasonably large local load.
	if *workers < 1 || *workers > 100 {
		fmt.Fprintln(os.Stderr, "-workers must be between 1 and 100")
		os.Exit(2)
	}
	if *duration < time.Second || *duration > time.Minute {
		fmt.Fprintln(os.Stderr, "-duration must be between 1s and 1m")
		os.Exit(2)
	}

	// Connect to the local server without TLS; this is intended for localhost testing only.
	conn, err := grpc.NewClient(
		"127.0.0.1:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "connect:", err)
		os.Exit(1)
	}
	defer conn.Close()

	client := computeapi.NewComputeClient(conn)
	// Confirm the compute RPC is ready before counting any load-test requests.
	readyCtx, readyCancel := context.WithTimeout(context.Background(), 5*time.Second)
	response, err := client.Square(
		readyCtx,
		&computeapi.SquareRequest{Value: 7},
		grpc.WaitForReady(true),
	)
	readyCancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "server is not ready:", err)
		os.Exit(1)
	}
	if response.GetResult() != 49 {
		fmt.Fprintln(os.Stderr, "server returned unexpected square result:", response.GetResult())
		os.Exit(1)
	}

	// This context stops all workers when the requested test duration expires.
	ctx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()

	// Atomic counters let multiple workers safely record results at the same time.
	var succeeded atomic.Uint64
	var failed atomic.Uint64
	start := time.Now()
	var wg sync.WaitGroup

	// Each worker repeatedly sends square RPCs until the test context expires.
	for range *workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				requestCtx, requestCancel := context.WithTimeout(ctx, 2*time.Second)
				response, err := client.Square(requestCtx, &computeapi.SquareRequest{Value: 7})
				requestCancel()
				if ctx.Err() != nil {
					return
				}
				if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) {
					return
				}
				if err != nil || response == nil || response.GetResult() != 49 {
					failureNumber := failed.Add(1)
					if err != nil {
						slog.Error(
							"square request failed",
							"failure", failureNumber,
							"error", err,
							"stack", string(debug.Stack()),
						)
					} else if response == nil {
						slog.Error(
							"square request returned no response",
							"failure", failureNumber,
							"stack", string(debug.Stack()),
						)
					} else {
						slog.Error(
							"square request returned unexpected result",
							"failure", failureNumber,
							"result", response.GetResult(),
							"stack", string(debug.Stack()),
						)
					}
					// Briefly back off after a failure instead of retrying in a tight loop.
					select {
					case <-ctx.Done():
						return
					case <-time.After(50 * time.Millisecond):
					}
					continue
				}
				succeeded.Add(1)
			}
		}()
	}

	wg.Wait()
	elapsed := time.Since(start)
	total := succeeded.Load() + failed.Load()
	// Report aggregate results and return a failing exit status if any RPC failed.
	fmt.Printf(
		"target=127.0.0.1:50051 duration=%s workers=%d requests=%d succeeded=%d failed=%d requests_per_second=%.2f\n",
		elapsed.Round(time.Millisecond),
		*workers,
		total,
		succeeded.Load(),
		failed.Load(),
		float64(total)/elapsed.Seconds(),
	)
	if failed.Load() > 0 {
		os.Exit(1)
	}
}
