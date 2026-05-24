package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/google/uuid"
	_ "github.com/sijms/go-ora/v2"
)

type config struct {
	Listen  string
	DSN     string
	Timeout time.Duration
}

type server struct {
	db      *sql.DB
	timeout time.Duration
	query   string
	rngMu   sync.Mutex
	rng     *rand.Rand
}

type event struct {
	EventID    string    `json:"event_id"`
	CustomerID string    `json:"customer_id"`
	EventTime  time.Time `json:"event_time"`
	Amount     float64   `json:"amount"`
	Status     string    `json:"status"`
	Payload    string    `json:"payload"`
}

func main() {
	cfg := config{}
	var timeout string

	flag.StringVar(&cfg.Listen, "listen", envOr("API_LISTEN", ":8088"), "HTTP listen address")
	flag.StringVar(&cfg.DSN, "oracle-dsn", envOr("ORACLE_DSN", "oracle://demo:demo@localhost:1521/FREEPDB1"), "Oracle DSN")
	flag.StringVar(&timeout, "timeout", envOr("ORACLE_TIMEOUT", "5s"), "per-request Oracle timeout")
	flag.Parse()

	parsedTimeout, err := time.ParseDuration(timeout)
	if err != nil {
		log.Fatalf("invalid timeout: %v", err)
	}
	cfg.Timeout = parsedTimeout

	db, err := newDB(cfg)
	if err != nil {
		log.Fatalf("connect oracle: %v", err)
	}
	defer db.Close()

	app := &server{
		db:      db,
		timeout: cfg.Timeout,
		query:   "INSERT INTO events (event_id, customer_id, event_time, amount, status, payload) VALUES (:1, :2, :3, :4, :5, :6)",
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", app.health)
	mux.HandleFunc("POST /events", app.insertRandomEvent)

	httpServer := &http.Server{
		Addr:              cfg.Listen,
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("api listening on %s", cfg.Listen)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

func newDB(cfg config) (*sql.DB, error) {
	db, err := sql.Open("oracle", cfg.DSN)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(8)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.db.PingContext(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "unhealthy",
			"error":  err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) insertRandomEvent(w http.ResponseWriter, r *http.Request) {
	item := s.newEvent()
	ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
	defer cancel()

	if _, err := s.db.ExecContext(
		ctx,
		s.query,
		item.EventID,
		item.CustomerID,
		item.EventTime,
		item.Amount,
		item.Status,
		item.Payload,
	); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (s *server) newEvent() event {
	statuses := []string{"created", "authorized", "captured", "failed"}

	s.rngMu.Lock()
	amount := float64(s.rng.Intn(100000)) / 100
	status := statuses[s.rng.Intn(len(statuses))]
	bucket := s.rng.Intn(1024)
	s.rngMu.Unlock()

	return event{
		EventID:    uuid.NewString(),
		CustomerID: uuid.NewString(),
		EventTime:  time.Now().UTC(),
		Amount:     amount,
		Status:     status,
		Payload:    fmt.Sprintf(`{"source":"api","bucket":%d}`, bucket),
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("write response: %v", err)
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
