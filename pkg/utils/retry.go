package utils

import (
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// rateLimitMinDelay is the shortest wait between rate limited attempts.
	rateLimitMinDelay = time.Second
	// rateLimitMaxDelay caps a single wait, whatever the server asks for.
	rateLimitMaxDelay = 60 * time.Second
	// rateLimitBackoffBase is the first wait when the server does not say how
	// long to wait. It doubles on each attempt up to rateLimitMaxDelay.
	rateLimitBackoffBase = 10 * time.Second
	// rateLimitWaitBudget is the total time spent waiting on a single request
	// before the last 429 response is handed back to the caller.
	rateLimitWaitBudget = 5 * time.Minute

	// rateLimitMaxBody limits how much of a 429 response body is discarded
	// before retrying, so that the connection can be reused.
	rateLimitMaxBody = 64 * 1024
	// epochThreshold separates a delay in seconds from a Unix timestamp in
	// RateLimit-Reset, as some servers send either.
	epochThreshold = 1e9
)

// rateLimitTransport retries requests answered with 429 Too Many Requests.
//
// A 429 is recoverable once the rate limit resets, so it is not counted as a
// failed attempt. Instead the time spent waiting is bounded by budget; when it
// would be exceeded, the last 429 response is returned untouched so that the
// caller can report the server's message. Every other response and error is
// returned as is.
type rateLimitTransport struct {
	client   *http.Client
	minDelay time.Duration
	maxDelay time.Duration
	backoff  time.Duration
	budget   time.Duration
}

var _ http.RoundTripper = (*rateLimitTransport)(nil)

func getRetryableClient(client *http.Client) *http.Client {
	return &http.Client{Transport: &rateLimitTransport{
		client:   client,
		minDelay: rateLimitMinDelay,
		maxDelay: rateLimitMaxDelay,
		backoff:  rateLimitBackoffBase,
		budget:   rateLimitWaitBudget,
	}}
}

// RoundTrip implements http.RoundTripper.
func (t *rateLimitTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var waited time.Duration
	for attempt := 0; ; attempt++ {
		resp, err := t.client.Do(req) //nolint:gosec // The request and its URL are the caller's, this only resends it.
		if err != nil || resp.StatusCode != http.StatusTooManyRequests {
			return resp, err
		}

		delay := t.delay(resp, attempt, time.Now())
		if !canRewind(req) || waited+delay > t.budget {
			// Hand the 429 back untouched so the caller can report its body.
			return resp, nil
		}
		waited += delay

		// Drain the body so the connection can be reused for the retry.
		if err := drainAndClose(resp.Body); err != nil {
			return nil, fmt.Errorf("unable to drain rate limited response: %w", err)
		}

		timer := time.NewTimer(delay)
		select {
		case <-req.Context().Done():
			timer.Stop()
			return nil, req.Context().Err()
		case <-timer.C:
		}

		req, err = rewind(req)
		if err != nil {
			return nil, fmt.Errorf("unable to resend rate limited request: %w", err)
		}
	}
}

// drainAndClose reads what is left of body, up to rateLimitMaxBody, and closes
// it. Both errors are returned.
func drainAndClose(body io.ReadCloser) error {
	_, err := io.Copy(io.Discard, io.LimitReader(body, rateLimitMaxBody))
	return errors.Join(err, body.Close())
}

// canRewind reports whether req can be sent again, which needs a body that
// can be recreated.
func canRewind(req *http.Request) bool {
	return req.Body == nil || req.Body == http.NoBody || req.GetBody != nil
}

// rewind returns a copy of req with a fresh body. It must only be called when
// canRewind is true.
func rewind(req *http.Request) (*http.Request, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return req, nil
	}
	body, err := req.GetBody()
	if err != nil {
		return nil, err
	}
	next := req.Clone(req.Context())
	next.Body = body
	return next, nil
}

// delay returns how long to wait before retrying a 429 response. It uses the
// first header the server sent, in order: Retry-After, RateLimit-Reset.
// Without either, it backs off exponentially on the attempt number.
//
// Hints given as a point in time are measured against the response's Date
// header, so a skewed local clock does not change the wait. now is only used
// when the response has no usable Date.
func (t *rateLimitTransport) delay(resp *http.Response, attempt int, now time.Time) time.Duration {
	if date, err := http.ParseTime(resp.Header.Get("Date")); err == nil {
		now = date
	}
	d, ok := retryAfter(resp.Header.Get("Retry-After"), now)
	if !ok {
		d, ok = rateLimitReset(resp.Header.Get("RateLimit-Reset"), now)
	}
	if !ok {
		mult := math.Pow(2, float64(attempt)) * float64(t.backoff)
		d = time.Duration(mult)
		if float64(d) != mult {
			d = t.maxDelay
		}
	}
	return min(max(d, t.minDelay), t.maxDelay)
}

// retryAfter parses a Retry-After value, either seconds or an HTTP date.
func retryAfter(v string, now time.Time) (time.Duration, bool) {
	if v == "" {
		return 0, false
	}
	if secs, err := strconv.ParseInt(v, 10, 64); err == nil {
		return time.Duration(secs) * time.Second, secs >= 0
	}
	if at, err := http.ParseTime(v); err == nil {
		return at.Sub(now), true
	}
	return 0, false
}

// rateLimitReset parses a RateLimit-Reset value: the seconds until the limit
// resets, or a Unix timestamp.
func rateLimitReset(v string, now time.Time) (time.Duration, bool) {
	secs, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
	if err != nil || secs < 0 || math.IsInf(secs, 0) || math.IsNaN(secs) {
		return 0, false
	}
	if secs >= epochThreshold {
		return time.Unix(int64(secs), 0).Sub(now), true
	}
	return time.Duration(math.Ceil(secs*1000)) * time.Millisecond, true
}
