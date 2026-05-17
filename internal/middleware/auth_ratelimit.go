package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// IPRateLimiter is an in-memory sliding-window limiter keyed by client IP.
// WHY: Auth endpoints (login, register, refresh) must be rate limited even
// when there's no JWT in the request and no Redis available. A brute-force
// against /auth/login is the typical first attack against any API.
//
// The limiter trades memory (one entry per active IP) for not needing Redis.
// A janitor goroutine prunes idle entries.
type IPRateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	limit    int
	window   time.Duration
	stop     chan struct{}
}

type visitor struct {
	hits     []time.Time
	lastSeen time.Time
}

// NewIPRateLimiter returns a limiter that allows `limit` requests per `window`
// per source IP. The janitor sweeps every `window` to drop stale visitors.
func NewIPRateLimiter(limit int, window time.Duration) *IPRateLimiter {
	l := &IPRateLimiter{
		visitors: make(map[string]*visitor),
		limit:    limit,
		window:   window,
		stop:     make(chan struct{}),
	}
	go l.janitor()
	return l
}

// Stop terminates the janitor goroutine. Safe to call once.
func (l *IPRateLimiter) Stop() {
	close(l.stop)
}

func (l *IPRateLimiter) janitor() {
	ticker := time.NewTicker(l.window)
	defer ticker.Stop()
	for {
		select {
		case <-l.stop:
			return
		case now := <-ticker.C:
			l.sweep(now)
		}
	}
}

func (l *IPRateLimiter) sweep(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	cutoff := now.Add(-2 * l.window)
	for ip, v := range l.visitors {
		if v.lastSeen.Before(cutoff) {
			delete(l.visitors, ip)
		}
	}
}

// allow checks whether `ip` is allowed under the current window. It rolls the
// sliding window forward and records the new hit if allowed.
func (l *IPRateLimiter) allow(ip string) (allowed bool, retryAfter time.Duration) {
	now := time.Now()
	windowStart := now.Add(-l.window)

	l.mu.Lock()
	defer l.mu.Unlock()

	v, ok := l.visitors[ip]
	if !ok {
		v = &visitor{hits: make([]time.Time, 0, l.limit+1)}
		l.visitors[ip] = v
	}
	v.lastSeen = now

	// Drop hits that fell off the window.
	keep := v.hits[:0]
	for _, t := range v.hits {
		if t.After(windowStart) {
			keep = append(keep, t)
		}
	}
	v.hits = keep

	if len(v.hits) >= l.limit {
		// Earliest hit dictates when one slot frees up.
		retry := v.hits[0].Add(l.window).Sub(now)
		if retry < 0 {
			retry = 0
		}
		return false, retry
	}
	v.hits = append(v.hits, now)
	return true, 0
}

// Handler is the Gin middleware. Use it on routes that need IP throttling
// before authentication, e.g. /auth/login and /auth/register.
func (l *IPRateLimiter) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		if ip == "" {
			// Fall back to RemoteAddr if ClientIP couldn't parse the chain.
			ip = c.Request.RemoteAddr
		}

		allowed, retry := l.allow(ip)
		if !allowed {
			c.Header("Retry-After", formatSecondsCeil(retry))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error":   "rate_limit_exceeded",
				"message": "too many requests from this IP; slow down",
				"code":    "RATE_LIMIT_IP",
			})
			return
		}
		c.Next()
	}
}

func formatSecondsCeil(d time.Duration) string {
	s := int64(d.Seconds())
	if d > 0 && time.Duration(s)*time.Second < d {
		s++
	}
	if s < 1 {
		s = 1
	}
	return itoa(s)
}

// Avoid the strconv import in this file.
func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	negative := n < 0
	if negative {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if negative {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
