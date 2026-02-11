package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAllow(t *testing.T) {
	l := New(Config{Rate: 5, Window: time.Second, Burst: 2})
	for i := 0; i < 7; i++ {
		ok, _, _ := l.Allow("test")
		if !ok { t.Errorf("request %d should be allowed", i) }
	}
	ok, _, _ := l.Allow("test")
	if ok { t.Error("8th request should be denied") }
}

func TestMiddleware(t *testing.T) {
	l := New(Config{Rate: 2, Window: time.Second, Burst: 0})
	handler := l.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	for i := 0; i < 3; i++ {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, httptest.NewRequest("GET", "/", nil))
		if i < 2 && rr.Code != 200 { t.Errorf("req %d: want 200, got %d", i, rr.Code) }
		if i == 2 && rr.Code != 429 { t.Errorf("req %d: want 429, got %d", i, rr.Code) }
	}
}

func TestDifferentKeys(t *testing.T) {
	l := New(Config{Rate: 1, Window: time.Second, Burst: 0})
	ok1, _, _ := l.Allow("a")
	ok2, _, _ := l.Allow("b")
	if !ok1 || !ok2 { t.Error("different keys should have separate limits") }
}

func BenchmarkAllow(b *testing.B) {
	l := New(Config{Rate: 10000, Window: time.Second})
	for i := 0; i < b.N; i++ { l.Allow("bench") }
}
