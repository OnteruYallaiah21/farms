package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"sri-renuka-dairy-api/internal/shared/response"
)

type visitor struct {
	count     int
	windowEnd time.Time
}

type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	limit    int
	window   time.Duration
	skip     func(*http.Request) bool
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		visitors: make(map[string]*visitor),
		limit:    limit,
		window:   window,
	}
}

// WithSkip registers a predicate; when it returns true the request is not counted.
func (l *RateLimiter) WithSkip(skip func(*http.Request) bool) *RateLimiter {
	l.skip = skip
	return l
}

func (l *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if l.skip != nil && l.skip(r) {
			next.ServeHTTP(w, r)
			return
		}
		key := ClientIP(r) + ":" + r.URL.Path
		if !l.allow(key) {
			response.Error(w, r, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (l *RateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	current, ok := l.visitors[key]
	if !ok || now.After(current.windowEnd) {
		l.visitors[key] = &visitor{count: 1, windowEnd: now.Add(l.window)}
		return true
	}
	if current.count >= l.limit {
		return false
	}
	current.count++
	return true
}

func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func IsLoopbackIP(ip string) bool {
	return ip == "127.0.0.1" || ip == "::1"
}
