package utils

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const konnectRateLimitBody = `{"code":8,"message":"rate limit exceeded for this cluster, retry later"}`

func TestRateLimitTransportDelay(t *testing.T) {
	now := time.Date(2026, 12, 15, 2, 37, 26, 0, time.UTC)
	tr := &rateLimitTransport{
		minDelay: time.Second,
		maxDelay: 60 * time.Second,
		backoff:  10 * time.Second,
	}

	tests := []struct {
		name    string
		header  http.Header
		attempt int
		want    time.Duration
	}{
		{
			name:   "Retry-After seconds",
			header: http.Header{"Retry-After": {"7"}},
			want:   7 * time.Second,
		},
		{
			name:   "Retry-After HTTP date",
			header: http.Header{"Retry-After": {now.Add(9 * time.Second).Format(http.TimeFormat)}},
			want:   9 * time.Second,
		},
		{
			name:   "RateLimit-Reset seconds",
			header: http.Header{"RateLimit-Reset": {"5"}},
			want:   5 * time.Second,
		},
		{
			name:   "RateLimit-Reset fractional is rounded up",
			header: http.Header{"RateLimit-Reset": {"2.0001"}},
			want:   2001 * time.Millisecond,
		},
		{
			name:   "RateLimit-Reset unix timestamp",
			header: http.Header{"RateLimit-Reset": {"1797302252"}}, // now + 6s
			want:   6 * time.Second,
		},
		{
			name:   "Retry-After wins over RateLimit-Reset",
			header: http.Header{"Retry-After": {"3"}, "RateLimit-Reset": {"5"}},
			want:   3 * time.Second,
		},
		{
			name: "no hints falls back to backoff",
			want: 10 * time.Second,
		},
		{
			name:   "unparsable hints fall back to backoff",
			header: http.Header{"Retry-After": {"soon"}, "RateLimit-Reset": {"-1"}},
			want:   10 * time.Second,
		},
		{
			name: "Retry-After HTTP date is measured against Date, not the local clock",
			header: http.Header{
				"Date":        {now.Add(-time.Hour).Format(http.TimeFormat)}, // Local clock is an hour ahead
				"Retry-After": {now.Add(-time.Hour + 9*time.Second).Format(http.TimeFormat)},
			},
			want: 9 * time.Second,
		},
		{
			name: "RateLimit-Reset timestamp is measured against Date, not the local clock",
			header: http.Header{
				"Date":            {now.Add(2 * time.Minute).Format(http.TimeFormat)}, // Local clock is behind
				"RateLimit-Reset": {"1797302372"},                                     // Date + 6s
			},
			want: 6 * time.Second,
		},
		{
			name:   "unparsable Date falls back to the local clock",
			header: http.Header{"Date": {"yesterday"}, "Retry-After": {now.Add(4 * time.Second).Format(http.TimeFormat)}},
			want:   4 * time.Second,
		},
		{
			name:    "backoff doubles per attempt",
			attempt: 2,
			want:    40 * time.Second,
		},
		{
			name:    "backoff is capped",
			attempt: 20,
			want:    60 * time.Second,
		},
		{
			name:    "backoff does not overflow",
			attempt: 5000,
			want:    60 * time.Second,
		},
		{
			name:   "zero reset is raised to the minimum",
			header: http.Header{"RateLimit-Reset": {"0"}},
			want:   time.Second,
		},
		{
			name:   "long hint is capped",
			header: http.Header{"Retry-After": {"3600"}},
			want:   60 * time.Second,
		},
		{
			name:   "Retry-After in the past is raised to the minimum",
			header: http.Header{"Retry-After": {now.Add(-time.Minute).Format(http.TimeFormat)}},
			want:   time.Second,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Canonicalize keys the way a real response would have them.
			header := http.Header{}
			for k, v := range tt.header {
				header[http.CanonicalHeaderKey(k)] = v
			}
			resp := &http.Response{StatusCode: http.StatusTooManyRequests, Header: header}
			assert.Equal(t, tt.want, tr.delay(resp, tt.attempt, now))
		})
	}
}

func closeBody(t *testing.T, resp *http.Response) {
	t.Helper()
	assert.NoError(t, resp.Body.Close())
}

// testRateLimitClient returns a client that never sleeps unless the server
// asks for it, with the given wait budget.
func testRateLimitClient(srv *httptest.Server, budget time.Duration) *http.Client {
	return &http.Client{Transport: &rateLimitTransport{
		client:   srv.Client(),
		maxDelay: time.Minute,
		backoff:  time.Second,
		budget:   budget,
	}}
}

func TestRateLimitTransportWaitsOutRateLimit(t *testing.T) {
	// More 429s than a fixed attempt limit would tolerate.
	const rateLimited = 15
	var attempts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		if attempts <= rateLimited {
			w.Header().Set("RateLimit-Reset", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	resp, err := testRateLimitClient(srv, time.Minute).Get(srv.URL)
	require.NoError(t, err)
	defer closeBody(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, rateLimited+1, attempts)
}

func TestRateLimitTransportReturnsRateLimitWhenBudgetExhausted(t *testing.T) {
	var attempts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.Header().Set("RateLimit-Reset", "5")
		w.WriteHeader(http.StatusTooManyRequests)
		_, err := w.Write([]byte(konnectRateLimitBody))
		assert.NoError(t, err)
	}))
	defer srv.Close()

	// A 5s wait does not fit in the budget, so the 429 is returned at once.
	resp, err := testRateLimitClient(srv, time.Second).Get(srv.URL)
	require.NoError(t, err)
	defer closeBody(t, resp)

	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	got, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.JSONEq(t, konnectRateLimitBody, string(got))
	assert.Equal(t, 1, attempts)
}

func TestRateLimitTransportDoesNotRetryOtherStatuses(t *testing.T) {
	var attempts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	resp, err := testRateLimitClient(srv, time.Minute).Get(srv.URL)
	require.NoError(t, err)
	defer closeBody(t, resp)

	assert.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
	assert.Equal(t, 1, attempts)
}

func TestRateLimitTransportResendsBody(t *testing.T) {
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		bodies = append(bodies, string(b))
		if len(bodies) < 3 {
			w.Header().Set("RateLimit-Reset", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	resp, err := testRateLimitClient(srv, time.Minute).Post(srv.URL, "application/json", strings.NewReader(`{"a":1}`))
	require.NoError(t, err)
	defer closeBody(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, []string{`{"a":1}`, `{"a":1}`, `{"a":1}`}, bodies)
}

func TestRateLimitTransportDoesNotRetryUnreplayableBody(t *testing.T) {
	var attempts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		w.Header().Set("RateLimit-Reset", "0")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	// An arbitrary reader gives http.NewRequest no GetBody.
	req, err := http.NewRequest(http.MethodPost, srv.URL, io.NopCloser(strings.NewReader("x")))
	require.NoError(t, err)
	resp, err := testRateLimitClient(srv, time.Minute).Do(req)
	require.NoError(t, err)
	defer closeBody(t, resp)

	assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	assert.Equal(t, 1, attempts)
}

func TestRateLimitTransportStopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		// Cancel while the transport is waiting out the Retry-After.
		go func() {
			time.Sleep(50 * time.Millisecond)
			cancel()
		}()
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	require.NoError(t, err)
	start := time.Now()
	resp, err := testRateLimitClient(srv, time.Hour).Do(req)
	if resp != nil {
		closeBody(t, resp)
	}

	require.ErrorIs(t, err, context.Canceled)
	assert.Less(t, time.Since(start), 5*time.Second)
}

func TestRateLimitTransportReturnsBodyErrors(t *testing.T) {
	t.Run("resending the body fails", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("RateLimit-Reset", "0")
			w.WriteHeader(http.StatusTooManyRequests)
		}))
		defer srv.Close()

		req, err := http.NewRequest(http.MethodPost, srv.URL, strings.NewReader("x"))
		require.NoError(t, err)
		errGetBody := errors.New("get body failed")
		req.GetBody = func() (io.ReadCloser, error) { return nil, errGetBody }

		resp, err := testRateLimitClient(srv, time.Minute).Do(req)
		if resp != nil {
			closeBody(t, resp)
		}
		require.ErrorIs(t, err, errGetBody)
	})

	t.Run("reading the rate limited response fails", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			conn, _, err := w.(http.Hijacker).Hijack()
			if !assert.NoError(t, err) {
				return
			}
			// Promise 10 bytes of body, send 3 and hang up.
			_, err = conn.Write([]byte("HTTP/1.1 429 Too Many Requests\r\nRateLimit-Reset: 0\r\nContent-Length: 10\r\n\r\nabc"))
			assert.NoError(t, err)
			assert.NoError(t, conn.Close())
		}))
		defer srv.Close()

		resp, err := testRateLimitClient(srv, time.Minute).Get(srv.URL)
		if resp != nil {
			closeBody(t, resp)
		}
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	})
}

func TestGetRetryableClientRetriesRateLimit(t *testing.T) {
	var attempts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts++
		if attempts == 1 {
			w.Header().Set("RateLimit-Reset", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	start := time.Now()
	resp, err := getRetryableClient(srv.Client()).Get(srv.URL)
	require.NoError(t, err)
	defer closeBody(t, resp)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, 2, attempts)
	// The default configuration honors the server's reset.
	assert.GreaterOrEqual(t, time.Since(start), time.Second)
}
