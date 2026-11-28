package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"drafdulu/backend/pkg/response"
)

type bucket struct {
	tokens float64
	last   time.Time
}

// Limiter membatasi request per key (mis. IP) memakai token bucket in-memory.
type Limiter struct {
	mu         sync.Mutex
	buckets    map[string]*bucket
	rate       float64
	burst      float64
	lastSweep  time.Time
	sweepEvery time.Duration
}

// NewLimiter membuat limiter dengan `limit` request per `window` untuk tiap key.
func NewLimiter(limit int, window time.Duration) *Limiter {
	return &Limiter{
		buckets:    make(map[string]*bucket),
		rate:       float64(limit) / window.Seconds(),
		burst:      float64(limit),
		sweepEvery: window,
	}
}

// Allow memakai waktu sekarang.
func (l *Limiter) Allow(key string) bool {
	return l.AllowAt(key, time.Now())
}

// AllowAt sama seperti Allow tetapi memakai waktu tertentu (untuk clock kustom/test).
func (l *Limiter) AllowAt(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}

	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens = min(l.burst, b.tokens+elapsed*l.rate)
		b.last = now
	}

	if b.tokens < 1 {
		return false
	}

	b.tokens--
	l.sweep(now)
	return true
}

// NewRateLimit membatasi jumlah request per IP memakai token bucket in-memory.
func NewRateLimit(limit int, window time.Duration) gin.HandlerFunc {
	limiter := NewLimiter(limit, window)

	return func(c *gin.Context) {
		if !limiter.Allow(c.ClientIP()) {
			response.Error(c, http.StatusTooManyRequests, response.CodeRateLimited,
				"Terlalu banyak permintaan. Coba lagi nanti ya.")
			return
		}
		c.Next()
	}
}

// sweep membuang bucket yang sudah lama tidak dipakai agar map tidak tumbuh terus.
func (l *Limiter) sweep(now time.Time) {
	if now.Sub(l.lastSweep) < l.sweepEvery {
		return
	}
	l.lastSweep = now

	idle := l.sweepEvery * 2
	for key, b := range l.buckets {
		if now.Sub(b.last) > idle {
			delete(l.buckets, key)
		}
	}
}
