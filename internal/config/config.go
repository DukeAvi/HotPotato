package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Duration time.Duration

func (d *Duration) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	v, err := time.ParseDuration(s)
	if err == nil {
		*d = Duration(v)
	}
	return err
}

type Backend struct {
	URL    string `json:"url"`
	Weight int    `json:"weight"`
}
type Config struct {
	Listen          string    `json:"listen"`
	Algorithm       string    `json:"algorithm"`
	Backends        []Backend `json:"backends"`
	Timeout         Duration  `json:"timeout"`
	DialTimeout     Duration  `json:"dial_timeout"`
	IdleTimeout     Duration  `json:"idle_timeout"`
	HealthInterval  Duration  `json:"health_interval"`
	ShutdownTimeout Duration  `json:"shutdown_timeout"`
	SlowStart       Duration  `json:"slow_start"`
}

func Load(r io.Reader) (Config, error) {
	c := Config{Listen: ":8080", Algorithm: "round_robin", Timeout: Duration(5 * time.Second), DialTimeout: Duration(time.Second), IdleTimeout: Duration(90 * time.Second), HealthInterval: Duration(2 * time.Second), ShutdownTimeout: Duration(10 * time.Second)}
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return c, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return c, errors.New("trailing json")
	}
	_, port, err := net.SplitHostPort(c.Listen)
	p, e := strconv.Atoi(port)
	if err != nil || e != nil || p < 1 || p > 65535 {
		return c, errors.New("invalid listen address")
	}
	if c.Timeout <= 0 || c.DialTimeout <= 0 || c.IdleTimeout <= 0 || c.HealthInterval <= 0 || c.ShutdownTimeout <= 0 || c.SlowStart < 0 {
		return c, errors.New("invalid duration")
	}
	if c.Algorithm != "round_robin" && c.Algorithm != "weighted" && c.Algorithm != "random" && c.Algorithm != "least_active" && c.Algorithm != "two_choices" && c.Algorithm != "consistent_hash" {
		return c, fmt.Errorf("unknown algorithm %q", c.Algorithm)
	}
	if len(c.Backends) == 0 {
		return c, errors.New("no backends")
	}
	seen := map[string]bool{}
	for _, b := range c.Backends {
		u, err := url.Parse(b.URL)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || strings.ContainsAny(b.URL, "?#") || (u.Path != "" && u.Path != "/") || b.Weight < 1 || b.Weight > 1000 {
			return c, fmt.Errorf("invalid backend %q", b.URL)
		}
		if port := u.Port(); port != "" {
			n, err := strconv.ParseUint(port, 10, 16)
			if err != nil || n == 0 {
				return c, errors.New("invalid backend port")
			}
		}
		key := strings.TrimSuffix(b.URL, "/")
		if seen[key] {
			return c, errors.New("duplicate backend")
		}
		seen[key] = true
	}
	return c, nil
}
