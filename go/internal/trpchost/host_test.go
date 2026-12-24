package trpchost

import (
	"context"
	"errors"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"trpc.group/trpc-go/trpc-go/errs"
	"trpc.group/trpc-go/trpc-go/filter"

	"github.com/EthanShen10086/bilibili-live-monitor/go/internal/monitor"
)

func TestHTTPHealthAndStatus(t *testing.T) {
	root := t.TempDir()
	h := Handler(root)
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/healthz", nil))
	if r.Code != 503 {
		t.Fatal(r.Code)
	}
	monitor.AtomicJSON(filepath.Join(root, "var/status.json"), monitor.Status{Running: true, State: "outside_window", Updated: time.Now().UnixMilli()})
	r = httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/healthz", nil))
	if r.Code != 200 {
		t.Fatal(r.Code)
	}
	r = httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("POST", "/status", nil))
	if r.Code != 405 {
		t.Fatal(r.Code)
	}
	monitor.AtomicJSON(filepath.Join(root, "var/status.json"), monitor.Status{Running: true, State: "blocked", Updated: time.Now().UnixMilli()})
	r = httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/healthz", nil))
	if r.Code != 503 {
		t.Fatal(r.Code)
	}
}
func TestFrameworkConfigLoopback(t *testing.T) {
	c, e := LoadConfig("../..")
	if e != nil || c.Server.Service[0].IP != "127.0.0.1" {
		t.Fatal(c, e)
	}
}

func TestStatusCacheDoesNotCacheHealth(t *testing.T) {
	root := t.TempDir()
	cache := monitor.NewMemoryCache()
	h := HandlerWithCache(root, cache)
	monitor.AtomicJSON(filepath.Join(root, "var/status.json"), monitor.Status{Running: true, State: "healthy", Updated: time.Now().UnixMilli()})
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/status", nil))
	if r.Code != 200 || r.Header().Get("Cache-Control") != "no-store" {
		t.Fatal(r.Code)
	}
	monitor.AtomicJSON(filepath.Join(root, "var/status.json"), monitor.Status{Running: false, State: "stopped", Updated: time.Now().UnixMilli()})
	r = httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/healthz", nil))
	if r.Code != 503 {
		t.Fatal("health cached", r.Code)
	}
	monitor.AtomicJSON(filepath.Join(root, "var/status.json"), monitor.Status{Running: true, State: "standby", Updated: time.Now().UnixMilli()})
	r = httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/healthz", nil))
	if r.Code != 200 {
		t.Fatal("healthy standby rejected", r.Code)
	}
}

func TestLiveReadyAndMetrics(t *testing.T) {
	root := t.TempDir()
	h := Handler(root)
	r := httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/livez", nil))
	if r.Code != 200 {
		t.Fatal("livez", r.Code)
	}
	r = httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/readyz", nil))
	if r.Code != 503 {
		t.Fatal("readyz", r.Code)
	}
	monitor.AtomicJSON(filepath.Join(root, "var/status.json"), monitor.Status{Running: true, State: "healthy", Updated: time.Now().UnixMilli()})
	r = httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/readyz", nil))
	if r.Code != 200 {
		t.Fatal("readyz healthy", r.Code)
	}
	r = httptest.NewRecorder()
	h.ServeHTTP(r, httptest.NewRequest("GET", "/metrics", nil))
	body := r.Body.String()
	if r.Code != 200 || !strings.Contains(body, "live_monitor_up 1") || !strings.Contains(body, "live_monitor_worker_healthy 1") {
		t.Fatal(r.Code, body)
	}
}

func TestRecoveryFilterReturnsSystemErr(t *testing.T) {
	_, err := RecoveryServerFilter(context.Background(), nil, func(context.Context, interface{}) (interface{}, error) {
		panic("token=leaked-secret")
	})
	var fe *errs.Error
	if !errors.As(err, &fe) || fe.Code != errs.RetServerSystemErr {
		t.Fatal(err)
	}
	if strings.Contains(err.Error(), "leaked-secret") {
		t.Fatal(err)
	}
	if filter.GetServer("recovery") == nil {
		t.Fatal("recovery filter not registered")
	}
}

func TestLoadConfigRequiresRecoveryFilter(t *testing.T) {
	c, e := LoadConfig("../..")
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, name := range c.Server.Filter {
		if name == "recovery" {
			found = true
		}
	}
	if !found {
		t.Fatal(c.Server.Filter)
	}
}
