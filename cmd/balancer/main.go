package main

import (
	"flag"
	"hotpotato/internal/config"
	"hotpotato/internal/proxy"
	"log"
	"net/http"
	"os"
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
	s := http.Server{Addr: cfg.Listen, Handler: p, ReadHeaderTimeout: time.Duration(cfg.Timeout), IdleTimeout: time.Duration(cfg.IdleTimeout)}
	log.Fatal(s.ListenAndServe())
}
