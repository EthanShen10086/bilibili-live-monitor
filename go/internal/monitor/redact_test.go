package monitor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactRemovesSecretsTokensAndWebhooks(t *testing.T) {
	hook := "https://open.feishu.cn/open-apis/bot/v2/hook/" + "liveSecretHook"
	t.Setenv("FEISHU_WEBHOOK", hook)
	t.Setenv("FEISHU_WEBHOOK_SECRET", "super-secret-sign")
	t.Setenv("MONITOR_POSTGRES_DSN", "postgres://monitor:db-password@127.0.0.1:5432/monitor")
	in := "webhook=" + hook + " sign=super-secret-sign dsn=postgres://monitor:db-password@127.0.0.1:5432/monitor Authorization: Bearer tenant-token-value"
	out := Redact(in)
	for _, leak := range []string{"liveSecretHook", "super-secret-sign", "db-password", "tenant-token-value"} {
		if strings.Contains(out, leak) {
			t.Fatalf("leaked %q in %q", leak, out)
		}
	}
	if !strings.Contains(out, redacted) {
		t.Fatal(out)
	}
}

func TestAppendBoundedLogRedactsSecrets(t *testing.T) {
	t.Setenv("FEISHU_WEBHOOK_SECRET", "log-secret-value")
	file := filepath.Join(t.TempDir(), "events.log")
	if e := AppendBoundedLog(file, []byte("token=log-secret-value\n")); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(b), "log-secret-value") {
		t.Fatal(string(b))
	}
}
