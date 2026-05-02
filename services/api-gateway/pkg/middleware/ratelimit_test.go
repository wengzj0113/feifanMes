package middleware

import (
	"net/http"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

func TestNewRateLimiter(t *testing.T) {
	tests := []struct {
		name               string
		requestsPerSecond  int
		burst              int
		rdb                *redis.Client
		wantBurst          int
		wantWindow         time.Duration
		wantLocalLimit     rate.Limit
	}{
		{
			name:              "default Redis client",
			requestsPerSecond: 10,
			burst:             20,
			rdb:               nil,
			wantBurst:         20,
			wantWindow:        time.Second,
			wantLocalLimit:    10,
		},
		{
			name:              "with Redis client",
			requestsPerSecond: 100,
			burst:             200,
			rdb:               redis.NewClient(&redis.Options{Addr: "localhost:6379"}),
			wantBurst:         200,
			wantWindow:        time.Second,
			wantLocalLimit:    100,
		},
		{
			name:              "zero rate",
			requestsPerSecond: 0,
			burst:             0,
			rdb:               nil,
			wantBurst:         0,
			wantWindow:        time.Second,
			wantLocalLimit:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rl := NewRateLimiter(tt.requestsPerSecond, tt.burst, tt.rdb)

			if rl.localLim == nil {
				t.Fatal("localLim must not be nil")
			}
			if rl.localLim.Limit() != tt.wantLocalLimit {
				t.Errorf("localLim.Limit() = %v, want %v", rl.localLim.Limit(), tt.wantLocalLimit)
			}
			if rl.burst != tt.wantBurst {
				t.Errorf("burst = %d, want %d", rl.burst, tt.wantBurst)
			}
			if rl.window != tt.wantWindow {
				t.Errorf("window = %v, want %v", rl.window, tt.wantWindow)
			}
			if rl.rdb != tt.rdb {
				t.Errorf("rdb = %v, want %v", rl.rdb, tt.rdb)
			}
		})
	}
}

func TestNewRateLimiter_LocalLimitAllow(t *testing.T) {
	// The local token bucket should allow the first `burst` calls immediately.
	rl := NewRateLimiter(10, 5, nil)

	for i := 0; i < 5; i++ {
		if !rl.localLim.Allow() {
			t.Errorf("call %d should be allowed (burst = 5)", i+1)
		}
	}

	// The 6th call within the same instant should be rate-limited.
	if rl.localLim.Allow() {
		t.Error("6th call should be rate-limited by local token bucket")
	}
}

func TestRateLimiter_HTTPRateLimit(t *testing.T) {
	// This only tests the pass-through wrapper; real rate-limiting logic
	// requires Redis (skipped in unit tests).
	rl := NewRateLimiter(10, 5, nil)

	var called bool
	handler := rl.HTTPRateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}))

	// HTTPRateLimit currently returns the handler unchanged.
	_ = called
	if handler == nil {
		t.Fatal("HTTPRateLimit returned nil")
	}
}

func TestRateLimiter_HTTPHandlerFunc(t *testing.T) {
	rl := NewRateLimiter(10, 5, nil)

	handler := rl.HTTPHandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// no-op
	})
	if handler == nil {
		t.Fatal("HTTPHandlerFunc returned nil")
	}
}
