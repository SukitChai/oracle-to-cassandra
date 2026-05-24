package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cassandra-cdc-oracle-demo/loadgen/internal/loadgen"
)

func main() {
	var cfg loadgen.Config
	var duration string
	var timeout string

	flag.StringVar(&cfg.DSN, "oracle-dsn", envOr("ORACLE_DSN", "oracle://demo:demo@localhost:1521/FREEPDB1"), "Oracle DSN")
	flag.StringVar(&timeout, "timeout", envOr("ORACLE_TIMEOUT", "5s"), "per-insert Oracle timeout")
	flag.IntVar(&cfg.TargetRPS, "rps", 1000, "target writes per second; set 0 for unlimited")
	flag.IntVar(&cfg.Workers, "workers", 128, "number of concurrent workers")
	flag.IntVar(&cfg.BatchSize, "batch-size", 64, "number of generated events per worker fetch")
	flag.StringVar(&duration, "duration", "60s", "load duration, for example 30s, 5m, 1h")
	flag.Parse()

	parsedDuration, err := time.ParseDuration(duration)
	if err != nil {
		log.Fatalf("invalid duration: %v", err)
	}
	parsedTimeout, err := time.ParseDuration(timeout)
	if err != nil {
		log.Fatalf("invalid timeout: %v", err)
	}
	cfg.Duration = parsedDuration
	cfg.Timeout = parsedTimeout

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	stats, err := loadgen.Run(ctx, cfg)
	if err != nil {
		log.Fatalf("load test failed: %v", err)
	}

	printStats(stats)
}

func printStats(stats loadgen.Stats) {
	elapsed := stats.EndedAt.Sub(stats.StartedAt).Seconds()
	if elapsed <= 0 {
		elapsed = 1
	}

	fmt.Printf("\n")
	fmt.Printf("duration_seconds=%.2f\n", elapsed)
	fmt.Printf("attempted=%d\n", stats.Attempted)
	fmt.Printf("successful=%d\n", stats.Successful)
	fmt.Printf("failed=%d\n", stats.Failed)
	fmt.Printf("achieved_success_rps=%.2f\n", float64(stats.Successful)/elapsed)
	fmt.Printf("p50_latency_ms=%.2f\n", stats.Latency.P50.Seconds()*1000)
	fmt.Printf("p95_latency_ms=%.2f\n", stats.Latency.P95.Seconds()*1000)
	fmt.Printf("p99_latency_ms=%.2f\n", stats.Latency.P99.Seconds()*1000)
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
