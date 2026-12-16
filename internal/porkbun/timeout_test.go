package porkbun

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A response that sends headers and then stalls holds the client's only
// request slot. Without a deadline every other Porkbun call in the run waits
// behind it until Terraform itself is cancelled.
func TestStalledResponseTimesOut(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.(http.Flusher).Flush() //nolint:forcetypeassert // httptest's writer flushes
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)

	c, err := New(Config{BaseURL: srv.URL, MaxRetries: 0, Timeout: 200 * time.Millisecond})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := c.GetNameservers(context.Background(), "example.com")
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("a stalled response must be an error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("call did not time out")
	}
}

func TestDefaultTimeoutIsSet(t *testing.T) {
	t.Parallel()

	c, err := New(Config{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := c.http.HTTPClient.Timeout; got != DefaultTimeout {
		t.Errorf("HTTPClient.Timeout = %v, want %v", got, DefaultTimeout)
	}
}

// An API that ignores `start` returns the same full page forever.
func TestListDomainsStopsWhenPagingDoesNotAdvance(t *testing.T) {
	t.Parallel()

	var page strings.Builder
	page.WriteString(`{"status":"SUCCESS","domains":[`)
	for i := range 1000 {
		if i > 0 {
			page.WriteByte(',')
		}
		fmt.Fprintf(&page, `{"domain":"d%d.example"}`, i)
	}
	page.WriteString(`]}`)

	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		if calls > 5 {
			t.Error("ListDomains kept paging")
			_, _ = w.Write([]byte(`{"status":"SUCCESS","domains":[]}`))
			return
		}
		_, _ = w.Write([]byte(page.String()))
	}))
	defer srv.Close()

	_, err := testClient(t, srv.URL).ListDomains(context.Background(), ListDomainsOptions{})
	if err == nil {
		t.Fatal("a repeated page must be an error, not a silently duplicated list")
	}
	if !strings.Contains(err.Error(), "did not advance") {
		t.Errorf("error = %q", err)
	}
}
