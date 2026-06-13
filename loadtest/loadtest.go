// loadtest is a simple CLI load tester for the API Gateway.
//
// Usage:
//
//	go run loadtest/loadtest.go -url http://localhost:8080/users/1 -n 1000 -c 50
//
// Flags:
//
//	-url   Target URL to hit             (default: http://localhost:8080/users/1)
//	-n     Total number of requests      (default: 1000)
//	-c     Concurrent workers            (default: 50)
//	-m     HTTP method                   (default: GET)
//	-t     Per-request timeout (seconds) (default: 10)
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// result holds the outcome of a single request.
type result struct {
	statusCode int
	latency    time.Duration
	err        error
}

func main() {
	url := flag.String("url", "http://localhost:8080/users/1", "Target URL")
	total := flag.Int("n", 1000, "Total number of requests")
	concurrency := flag.Int("c", 50, "Number of concurrent workers")
	method := flag.String("m", "GET", "HTTP method")
	timeoutSec := flag.Int("t", 10, "Per-request timeout in seconds")
	flag.Parse()

	if *total <= 0 || *concurrency <= 0 {
		fmt.Fprintln(os.Stderr, "error: -n and -c must be positive integers")
		os.Exit(1)
	}

	client := &http.Client{
		Timeout: time.Duration(*timeoutSec) * time.Second,
	}

	fmt.Printf("\nLoad Test\n")
	fmt.Printf("   URL         : %s\n", *url)
	fmt.Printf("   Method      : %s\n", *method)
	fmt.Printf("   Requests    : %d\n", *total)
	fmt.Printf("   Concurrency : %d workers\n\n", *concurrency)

	jobs := make(chan struct{}, *total)
	for i := 0; i < *total; i++ {
		jobs <- struct{}{}
	}
	close(jobs)

	results := make(chan result, *total)

	var (
		wg      sync.WaitGroup
		started = time.Now()
	)

	for w := 0; w < *concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range jobs {
				results <- send(client, *method, *url)
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var (
		success    int64
		failures   int64
		latencies  []float64
		statusMap  = make(map[int]int)
		statusMu   sync.Mutex
	)

	for r := range results {
		if r.err != nil || r.statusCode >= 500 {
			atomic.AddInt64(&failures, 1)
		} else {
			atomic.AddInt64(&success, 1)
		}

		latencies = append(latencies, float64(r.latency.Milliseconds()))

		statusMu.Lock()
		statusMap[r.statusCode]++
		statusMu.Unlock()
	}

	elapsed := time.Since(started)

	sort.Float64s(latencies)

	fmt.Printf("Results\n")
	fmt.Printf("   Total time  : %s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("   Req/sec     : %.2f\n", float64(*total)/elapsed.Seconds())
	fmt.Printf("   Success  : %d\n", success)
	fmt.Printf("   Failures : %d\n", failures)
	fmt.Printf("\n⏱  Latency (ms)\n")
	fmt.Printf("   Min  : %.0f ms\n", latencies[0])
	fmt.Printf("   Max  : %.0f ms\n", latencies[len(latencies)-1])
	fmt.Printf("   Mean : %.2f ms\n", mean(latencies))
	fmt.Printf("   p50  : %.0f ms\n", percentile(latencies, 50))
	fmt.Printf("   p90  : %.0f ms\n", percentile(latencies, 90))
	fmt.Printf("   p99  : %.0f ms\n", percentile(latencies, 99))
	fmt.Printf("\nStatus codes\n")

	codes := make([]int, 0, len(statusMap))
	for code := range statusMap {
		codes = append(codes, code)
	}
	sort.Ints(codes)
	for _, code := range codes {
		fmt.Printf("   HTTP %d : %d\n", code, statusMap[code])
	}

	fmt.Println()
}

// send fires a single HTTP request and returns its result.
func send(client *http.Client, method, url string) result {
	start := time.Now()

	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return result{err: err, latency: time.Since(start)}
	}

	resp, err := client.Do(req)
	if err != nil {
		return result{err: err, latency: time.Since(start)}
	}
	defer resp.Body.Close()

	return result{
		statusCode: resp.StatusCode,
		latency:    time.Since(start),
	}
}

// mean returns the arithmetic mean of a slice of float64.
func mean(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	return sum / float64(len(vals))
}

// percentile returns the p-th percentile of a sorted slice.
func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)) * p / 100)
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}
