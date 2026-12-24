package trpchost

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	trpc "trpc.group/trpc-go/trpc-go"
	"trpc.group/trpc-go/trpc-go/errs"
	"trpc.group/trpc-go/trpc-go/filter"
	thttp "trpc.group/trpc-go/trpc-go/http"

	"github.com/EthanShen10086/bilibili-live-monitor/go/internal/monitor"
)

const ServiceName = "trpc.live.monitor.Status"

func init() {
	filter.Register("recovery", RecoveryServerFilter, nil)
}

// RecoveryServerFilter converts panics into tRPC RetServerSystemErr without leaking secrets.
func RecoveryServerFilter(ctx context.Context, req interface{}, next filter.ServerHandleFunc) (rsp interface{}, err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = errs.NewFrameError(errs.RetServerSystemErr, "internal server error")
			rsp = nil
		}
	}()
	return next(ctx, req)
}

func recoverHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func methodGET(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return false
	}
	return true
}

func workerReady(root string) (monitor.Status, bool) {
	s, e := monitor.ReadStatus(root)
	if e != nil || !s.Running || time.Now().UnixMilli()-s.Updated > 20000 || (s.State != "healthy" && s.State != "outside_window" && s.State != "standby") {
		return s, false
	}
	return s, true
}

func Handler(root string) http.Handler { return HandlerWithCache(root, nil) }
func HandlerWithCache(root string, cache monitor.Cache) http.Handler {
	cacheKey := "status:" + monitor.ID()
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		if !methodGET(w, r) {
			return
		}
		if cache != nil {
			if b, ok := cache.Get(r.Context(), cacheKey); ok {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "no-store")
				w.Write(b)
				return
			}
		}
		s, e := monitor.ReadStatus(root)
		if e != nil {
			http.Error(w, "worker not ready", http.StatusServiceUnavailable)
			return
		}
		s.LastError = monitor.Redact(s.LastError)
		s.QueueError = monitor.Redact(s.QueueError)
		w.Header().Set("Content-Type", "application/json")
		b, _ := json.Marshal(s)
		if cache != nil {
			cache.Put(r.Context(), cacheKey, b, 2*time.Second)
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Write(b)
	})
	health := func(w http.ResponseWriter, r *http.Request) {
		if !methodGET(w, r) {
			return
		}
		if _, ok := workerReady(root); !ok {
			http.Error(w, "worker unhealthy", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok\n"))
	}
	mux.HandleFunc("/healthz", health)
	mux.HandleFunc("/readyz", health)
	mux.HandleFunc("/livez", func(w http.ResponseWriter, r *http.Request) {
		if !methodGET(w, r) {
			return
		}
		w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		if !methodGET(w, r) {
			return
		}
		s, ready := workerReady(root)
		running := 0
		if s.Running {
			running = 1
		}
		healthy := 0
		if ready {
			healthy = 1
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "# HELP live_monitor_up 1 if the status HTTP server is serving\n# TYPE live_monitor_up gauge\nlive_monitor_up 1\n# HELP live_monitor_worker_running 1 if the worker reports running\n# TYPE live_monitor_worker_running gauge\nlive_monitor_worker_running %d\n# HELP live_monitor_worker_healthy 1 if the worker is ready\n# TYPE live_monitor_worker_healthy gauge\nlive_monitor_worker_healthy %d\n", running, healthy)
	})
	return recoverHTTP(mux)
}
func LoadConfig(root string) (*trpc.Config, error) {
	b, e := os.ReadFile(filepath.Join(root, "trpc_go.yaml"))
	if e != nil {
		return nil, e
	}
	var c trpc.Config
	if yaml.Unmarshal(b, &c) != nil {
		return nil, fmt.Errorf("invalid trpc_go.yaml")
	}
	if len(c.Server.Service) != 1 || c.Server.Service[0].Name != ServiceName || c.Server.Service[0].Protocol != "http" {
		return nil, fmt.Errorf("expected one HTTP Status service")
	}
	service := c.Server.Service[0]
	if service.Address != "" || service.Nic != "" || c.Server.Admin.Nic != "" {
		return nil, fmt.Errorf("use explicit loopback IPs, not address/NIC overrides")
	}
	for _, ip := range []string{service.IP, c.Server.Admin.IP} {
		v := net.ParseIP(ip)
		if v == nil || !v.IsLoopback() {
			return nil, fmt.Errorf("tRPC status/admin must listen on loopback")
		}
	}
	if service.Port == 0 || c.Server.Admin.Port == 0 || service.Port == c.Server.Admin.Port {
		return nil, fmt.Errorf("invalid status/admin ports")
	}
	if len(c.Plugins) > 0 {
		return nil, fmt.Errorf("this standalone adapter does not initialize external plugins")
	}
	if !hasFilter(c.Server.Filter, "recovery") && !hasFilter(service.Filter, "recovery") {
		return nil, fmt.Errorf("tRPC recovery filter is required")
	}
	return &c, nil
}
func hasFilter(filters []string, name string) bool {
	for _, f := range filters {
		if strings.TrimSpace(f) == name {
			return true
		}
	}
	return false
}
func Run(ctx context.Context, o monitor.Options) error {
	c, e := monitor.PrepareRun(ctx, o)
	if e != nil {
		return e
	}
	cfg, e := LoadConfig(o.Root)
	if e != nil {
		return e
	}
	server := trpc.NewServerWithConfig(cfg)
	var cache monitor.Cache
	if c.Platform.CacheMode() == "redis" {
		cache, e = monitor.OpenCache(c)
		if e != nil {
			return e
		}
		defer cache.Close()
	}
	thttp.RegisterNoProtocolServiceMux(server.Service(ServiceName), HandlerWithCache(o.Root, cache))
	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	workerDone := make(chan error, 1)
	serverDone := make(chan error, 1)
	server.RegisterOnShutdown(cancel)
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				workerDone <- fmt.Errorf("worker panic recovered: %s", monitor.Redact(fmt.Sprint(rec)))
			}
		}()
		workerDone <- monitor.Run(workerCtx, o.Root, c, monitor.NewHTTP())
	}()
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				serverDone <- fmt.Errorf("tRPC server panic recovered: %s", monitor.Redact(fmt.Sprint(rec)))
			}
		}()
		serverDone <- server.Serve()
	}()
	var runErr error
	workerFinished := false
	select {
	case runErr = <-workerDone:
		workerFinished = true
	case runErr = <-serverDone:
	case <-ctx.Done():
	}
	cancel()
	closeDone := make(chan struct{})
	go func() {
		defer close(closeDone)
		defer func() { recover() }()
		server.Close(nil)
	}()
	if !workerFinished {
		select {
		case e := <-workerDone:
			if runErr == nil {
				runErr = e
			}
		case <-time.After(30 * time.Second):
			return fmt.Errorf("worker graceful shutdown timed out")
		}
	}
	select {
	case <-closeDone:
	case <-time.After(15 * time.Second):
		return fmt.Errorf("tRPC shutdown timed out")
	}
	return runErr
}
