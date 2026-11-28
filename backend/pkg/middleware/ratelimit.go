package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type bucket struct {
	tokens float64
	last   time.Time
}

type rateLimiter struct {
	mu         sync.Mutex
	buckets    map[string]*bucket
	rate       float64
	burst      float64
	now        func() time.Time
	lastSweep  time.Time
	sweepEvery time.Duration
}

// NewRateLimit membatasi jumlah request per IP memakai token bucket in-memory.
func NewRateLimit(limit int, window time.Duration) gin.HandlerFunc {
	return newRateLimit(limit, window, time.Now)
}

func newRateLimit(limit int, window time.Duration, now func() time.Time) gin.HandlerFunc {
	rl := &rateLimiter{
		buckets:    make(map[string]*bucket),
		rate:       float64(limit) / window.Seconds(),
		burst:      float64(limit),
		now:        now,
		sweepEvery: window,
	}

	return func(c *gin.Context) {
		if !rl.allow(c.ClientIP()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Terlalu banyak permintaan. Coba lagi nanti ya.",
			})
			return
		}
		c.Next()
	}
}

func (rl *rateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{tokens: rl.burst, last: now}
		rl.buckets[key] = b
	}

	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens = min(rl.burst, b.tokens+elapsed*rl.rate)
		b.last = now
	}

	if b.tokens < 1 {
		return false
	}

	b.tokens--
	rl.sweep(now)
	return true
}

// sweep membuang bucket yang sudah lama tidak dipakai agar map tidak tumbuh terus.
func (rl *rateLimiter) sweep(now time.Time) {
	if now.Sub(rl.lastSweep) < rl.sweepEvery {
		return
	}
	rl.lastSweep = now

	idle := rl.sweepEvery * 2
	for key, b := range rl.buckets {
		if now.Sub(b.last) > idle {
			delete(rl.buckets, key)
		}
	}
}
