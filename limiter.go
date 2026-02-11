package ratelimit

import (
	"net/http"
	"strconv"
	"sync"
	"time"
)

type Config struct {
	Rate   int           `yaml:"rate"`
	Window time.Duration `yaml:"window"`
	Burst  int           `yaml:"burst"`
	KeyFunc func(r *http.Request) string
}

type Limiter struct {
	cfg     Config
	windows map[string]*window
	mu      sync.Mutex
}

type window struct {
	counts  []int
	start   time.Time
	total   int
}

func New(cfg Config) *Limiter {
	if cfg.Burst == 0 { cfg.Burst = cfg.Rate / 10 }
	if cfg.KeyFunc == nil { cfg.KeyFunc = IPKey }
	return &Limiter{cfg: cfg, windows: make(map[string]*window)}
}

func IPKey(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" { return xff }
	return r.RemoteAddr
}

func (l *Limiter) Allow(key string) (bool, int, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	w, ok := l.windows[key]
	if !ok || now.Sub(w.start) >= l.cfg.Window {
		w = &window{counts: make([]int, 10), start: now}
		l.windows[key] = w
	}
	bucket := int(now.Sub(w.start).Seconds()) % 10
	w.counts[bucket]++
	w.total++
	limit := l.cfg.Rate + l.cfg.Burst
	if w.total > limit {
		retry := l.cfg.Window - now.Sub(w.start)
		return false, limit - w.total, retry
	}
	return true, limit - w.total, 0
}

func (l *Limiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := l.cfg.KeyFunc(r)
		allowed, remaining, retry := l.Allow(key)
		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(l.cfg.Rate))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(int(retry.Seconds())+1))
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
