package loadgen

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	_ "github.com/sijms/go-ora/v2"
)

type Config struct {
	DSN       string
	Timeout   time.Duration
	TargetRPS int
	Workers   int
	BatchSize int
	Duration  time.Duration
}

type Stats struct {
	StartedAt  time.Time
	EndedAt    time.Time
	Attempted  int64
	Successful int64
	Failed     int64
	Latency    LatencyStats
}

type LatencyStats struct {
	P50 time.Duration
	P95 time.Duration
	P99 time.Duration
}

type counters struct {
	attempted  atomic.Int64
	successful atomic.Int64
	failed     atomic.Int64
}

type event struct {
	EventID    string
	CustomerID string
	EventTime  time.Time
	Amount     float64
	Status     string
	Payload    string
}

func Run(parent context.Context, cfg Config) (Stats, error) {
	if err := cfg.validate(); err != nil {
		return Stats{}, err
	}

	db, err := sql.Open("oracle", cfg.DSN)
	if err != nil {
		return Stats{}, err
	}
	defer db.Close()
	db.SetMaxOpenConns(cfg.Workers)
	db.SetMaxIdleConns(min(cfg.Workers, 32))
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(parent, cfg.Duration)
	defer cancel()
	if err := ping(ctx, db, cfg.Timeout); err != nil {
		return Stats{}, err
	}

	started := time.Now()
	var counts counters
	latencies := make(chan time.Duration, min(cfg.TargetRPS*int(cfg.Duration.Seconds())/10+cfg.Workers, 200000))
	jobs := make(chan event, cfg.Workers*cfg.BatchSize)
	errs := make(chan error, cfg.Workers)

	var workers sync.WaitGroup
	query := "INSERT INTO events (event_id, customer_id, event_time, amount, status, payload) VALUES (:1, :2, :3, :4, :5, :6)"

	for i := 0; i < cfg.Workers; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for item := range jobs {
				counts.attempted.Add(1)
				before := time.Now()
				execCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
				_, err := db.ExecContext(execCtx, query, item.EventID, item.CustomerID, item.EventTime, item.Amount, item.Status, item.Payload)
				cancel()
				if err != nil {
					counts.failed.Add(1)
					select {
					case errs <- err:
					default:
					}
					continue
				}
				counts.successful.Add(1)
				select {
				case latencies <- time.Since(before):
				default:
				}
			}
		}()
	}

	producerDone := make(chan struct{})
	go func() {
		defer close(producerDone)
		defer close(jobs)
		produce(ctx, cfg, jobs)
	}()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			<-producerDone
			workers.Wait()
			close(latencies)
			return buildStats(started, &counts, latencies), nil
		case <-ticker.C:
			printProgress(started, &counts)
		}
	}
}

func (cfg Config) validate() error {
	if cfg.DSN == "" {
		return errors.New("oracle DSN is required")
	}
	if cfg.Timeout <= 0 {
		return errors.New("timeout must be greater than zero")
	}
	if cfg.Workers <= 0 {
		return errors.New("workers must be greater than zero")
	}
	if cfg.BatchSize <= 0 {
		return errors.New("batch-size must be greater than zero")
	}
	if cfg.Duration <= 0 {
		return errors.New("duration must be greater than zero")
	}
	return nil
}

func produce(ctx context.Context, cfg Config, jobs chan<- event) {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	if cfg.TargetRPS <= 0 {
		for {
			select {
			case <-ctx.Done():
				return
			case jobs <- newEvent(rng):
			}
		}
	}

	tickInterval := 100 * time.Millisecond
	eventsPerTick := cfg.TargetRPS / int(time.Second/tickInterval)
	if eventsPerTick < 1 {
		eventsPerTick = 1
		tickInterval = time.Second / time.Duration(cfg.TargetRPS)
	}

	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for i := 0; i < eventsPerTick; i++ {
				select {
				case <-ctx.Done():
					return
				case jobs <- newEvent(rng):
				}
			}
		}
	}
}

func newEvent(rng *rand.Rand) event {
	statuses := []string{"created", "authorized", "captured", "failed"}
	return event{
		EventID:    uuid.NewString(),
		CustomerID: uuid.NewString(),
		EventTime:  time.Now().UTC(),
		Amount:     float64(rng.Intn(100000)) / 100,
		Status:     statuses[rng.Intn(len(statuses))],
		Payload:    fmt.Sprintf(`{"source":"loadgen","bucket":%d}`, rng.Intn(1024)),
	}
}

func ping(ctx context.Context, db *sql.DB, timeout time.Duration) error {
	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return db.PingContext(pingCtx)
}

func buildStats(started time.Time, counts *counters, latencies <-chan time.Duration) Stats {
	values := make([]time.Duration, 0, len(latencies))
	for latency := range latencies {
		values = append(values, latency)
	}
	sort.Slice(values, func(i, j int) bool {
		return values[i] < values[j]
	})

	return Stats{
		StartedAt:  started,
		EndedAt:    time.Now(),
		Attempted:  counts.attempted.Load(),
		Successful: counts.successful.Load(),
		Failed:     counts.failed.Load(),
		Latency: LatencyStats{
			P50: percentile(values, 0.50),
			P95: percentile(values, 0.95),
			P99: percentile(values, 0.99),
		},
	}
}

func percentile(values []time.Duration, rank float64) time.Duration {
	if len(values) == 0 {
		return 0
	}
	idx := int(float64(len(values)-1) * rank)
	return values[idx]
}

func printProgress(started time.Time, counts *counters) {
	elapsed := time.Since(started).Seconds()
	if elapsed <= 0 {
		elapsed = 1
	}
	successful := counts.successful.Load()
	failed := counts.failed.Load()
	fmt.Printf(
		"elapsed=%.0fs successful=%d failed=%d success_rps=%.2f\n",
		elapsed,
		successful,
		failed,
		float64(successful)/elapsed,
	)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
