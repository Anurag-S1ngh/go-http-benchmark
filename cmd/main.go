package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

func main() {
	websiteURL := flag.String("url", "", "defines the target website url")
	concurrentWorkers := flag.Int("c", 1, "defines number of concurrent workers")
	totalRequestCount := flag.Int("n", 100, "defines total number of requests to send")

	flag.Parse()

	var wg sync.WaitGroup
	var mu sync.Mutex
	totalRequestMade := 0
	var totaltimeTaken float64 = 0
	latencies := []float64{}

	file, err := os.OpenFile("summary.csv", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()

	w := csv.NewWriter(file)
	defer w.Flush()

	upperVal := int(math.Ceil((float64(*totalRequestCount)) / float64(*concurrentWorkers)))

	startWallClockTime := time.Now()
	for range *concurrentWorkers {
		wg.Go(func() {
			for range upperVal {
				mu.Lock()
				if totalRequestMade >= *totalRequestCount {
					mu.Unlock()
					return
				}
				totalRequestMade++
				mu.Unlock()
				startReqTime := time.Now()
				resp, err := http.Get(*websiteURL)
				if err != nil {
					continue
				}
				resp.Body.Close()

				respTimeSeconds := float64(time.Since(startReqTime).Seconds())

				mu.Lock()
				latencies = append(latencies, respTimeSeconds)
				totaltimeTaken = totaltimeTaken + respTimeSeconds

				fmt.Printf("\rProgress: %d/%d", totalRequestMade, *totalRequestCount)
				mu.Unlock()
			}
		})
	}
	wg.Wait()

	fmt.Println()
	fmt.Println()

	sort.Float64s(latencies)
	minResponseTimeSeconds := latencies[0]
	maxResponseTimeSeconds := latencies[len(latencies)-1]
	totalWallClockTime := time.Since(startWallClockTime).Seconds()
	middle := len(latencies) / 2
	var p50 float64
	if len(latencies)%2 == 0 {
		p50 = (latencies[middle-1] + latencies[middle]) / 2
	} else {
		p50 = latencies[middle]
	}
	p90Index := int(0.9 * float64(len(latencies)))
	p90 := latencies[p90Index]
	p99Index := int(0.99 * float64(len(latencies)))
	p99 := latencies[p99Index]

	fmt.Println("Avg:", totaltimeTaken/float64(len(latencies)))
	fmt.Println("Min:", minResponseTimeSeconds)
	fmt.Println("Max:", maxResponseTimeSeconds)
	fmt.Println("Request per seconds:", float64(len(latencies))/(totalWallClockTime))
	fmt.Println("p50", p50)
	fmt.Println("p90", p90)
	fmt.Println("p99", p99)
	fmt.Println("Success:", len(latencies))
	fmt.Println("Failure:", *totalRequestCount-len(latencies))

	info, _ := file.Stat()
	if info.Size() == 0 {
		w.Write([]string{
			"timestamp", "url", "total_requests", "concurrency", "success", "failure", "avg_latency", "min_latency", "max_latency", "p50", "p90", "p99", "request_per_second", "total_duration",
		})
		w.Flush()
	}

	w.Write([]string{
		time.Now().Format(time.RFC3339),
		*websiteURL,
		fmt.Sprintf("%d", *totalRequestCount),
		fmt.Sprintf("%d", *concurrentWorkers),
		fmt.Sprintf("%d", len(latencies)),
		fmt.Sprintf("%d", *totalRequestCount-len(latencies)),
		fmt.Sprintf("%.6f", totaltimeTaken/float64(len(latencies))),
		fmt.Sprintf("%.6f", minResponseTimeSeconds),
		fmt.Sprintf("%.6f", maxResponseTimeSeconds),
		fmt.Sprintf("%.6f", p50),
		fmt.Sprintf("%.6f", p90),
		fmt.Sprintf("%.6f", p99),
		fmt.Sprintf("%.2f", float64(len(latencies))/totalWallClockTime),
		fmt.Sprintf("%.2f", totalWallClockTime),
	})
}
