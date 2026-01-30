package main

import (
	"context"
	"errors"
	"flag"
	"hotpotato/internal/config"
	"hotpotato/internal/health"
	"hotpotato/internal/proxy"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	path := flag.String("config", "configs/local.json", "configuration file")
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
	s := http.Server{Addr: cfg.Listen, Handler: p, ReadHeaderTimeout: time.Duration(cfg.Timeout), IdleTimeout: time.Duration(cfg.IdleTimeout)}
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
