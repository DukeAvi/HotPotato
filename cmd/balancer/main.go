package main

import (
	"context"
	"errors"
	"flag"
	"github.com/dukeavi/hotpotato/internal/config"
	"github.com/dukeavi/hotpotato/internal/health"
	"github.com/dukeavi/hotpotato/internal/proxy"
	"log"
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

func main() {
	path := flag.String("config", "configs/local.json", "configuration file")
	profile := flag.Bool("pprof", false, "serve debugging profiles")
	flag.Parse()
	f, err := os.Open(*path)
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := config.Load(f)
	f.Close()
	if err != nil {
		log.Fatal(err)
	}
	p := proxy.New(cfg)
	defer p.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	go health.Run(ctx, p.Pool, time.Duration(cfg.HealthInterval), time.Duration(cfg.Timeout))
	mux := http.NewServeMux()
	mux.Handle("/", p)
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) { p.Metrics.Write(w, p.Pool) })
	if *profile {
		runtime.SetMutexProfileFraction(5)
		mux.HandleFunc("/debug/pprof/", pprof.Index)
		mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
		mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
		mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
		mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	}
	s := http.Server{
		Addr:              cfg.Listen,
		Handler:           mux,
		ReadHeaderTimeout: time.Duration(cfg.Timeout),
		IdleTimeout:       time.Duration(cfg.IdleTimeout),
	}
	ln, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		log.Fatal(err)
	}
	if err := serve(ctx, &s, ln, time.Duration(cfg.ShutdownTimeout)); err != nil {
		log.Fatal(err)
	}
}
func serve(ctx context.Context, s *http.Server, ln net.Listener, timeout time.Duration) error {
	done := make(chan error, 1)
	go func() { done <- s.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	drain, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := s.Shutdown(drain); err != nil {
		s.Close()
		return err
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
