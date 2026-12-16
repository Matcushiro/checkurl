package httpcheck

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestChecker_200OK_ContainsAndSize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("Hello, World!"))
	}))
	defer srv.Close()

	ch := NewChecker(2*time.Second, "World")
	res := ch.Check(context.Background(), srv.URL)

	if !res.OK {
		t.Fatalf("exepted OK=true, got OK=false (status=%d, err=%q)", res.Status, res.Error)
	}

	if res.Status != 200 {
		t.Fatalf("exepted status 200, got %d", res.Status)
	}

	if res.Match != true {
		t.Fatalf("exepted Match=true, got false")
	}

	if res.SizeBytes != int64(len("Hello, World!")) {
		t.Fatalf("exepted size = %d, got %d", len("Hello, World!"), res.SizeBytes)
	}

	if res.TTFBMs < 0 {
		t.Fatalf("exepted non-negative ttfb, got %d", res.TTFBMs)
	}
}

func TestChecker_302_LocationCaptured(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://example.com/next")
		w.WriteHeader(302)
	}))
	defer srv.Close()

	ch := NewChecker(2*time.Second, "")
	res := ch.Check(context.Background(), srv.URL)

	if res.Status != 302 {
		t.Fatalf("exepted status=302, got %d", res.Status)
	}

	if res.Location == "" {
		t.Fatal("exepted non-empty location")
	}

	if res.Location != "http://example.com/next" {
		t.Fatalf("exepted location %q, got %q", "http://example.com/next", res.Location)
	}
}

func TestChecker_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Microsecond)
		w.WriteHeader(200)
		_, _ = w.Write([]byte("late"))
	}))
	defer srv.Close()

	ch := NewChecker(50*time.Microsecond, "")
	res := ch.Check(context.Background(), srv.URL)

	if res.Error == "" {
		t.Fatalf("exepted non-empty error on timeout")
	}

	if !strings.Contains(res.Error, "context deadline exceeded") {
		t.Fatalf("exepted context deadline exceeded, got %q", res.Error)
	}
}
