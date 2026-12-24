package monitor

import (
	"os"
	"regexp"
	"strings"
)

const redacted = "[REDACTED]"

var secretEnvNames = []string{
	"FEISHU_WEBHOOK",
	"FEISHU_WEBHOOK_SECRET",
	"FEISHU_APP_ID",
	"FEISHU_APP_SECRET",
	"FEISHU_RECEIVE_ID",
	"BILI_APP_ID",
	"BILI_ACCESS_KEY_ID",
	"BILI_ACCESS_KEY_SECRET",
	"BILI_ANCHOR_CODE",
	"MONITOR_POSTGRES_DSN",
	"MONITOR_REDIS_URL",
	"POSTGRES_PASSWORD",
	"REDIS_PASSWORD",
}

var redactPatterns = []*regexp.Regexp{
	regexp.MustCompile(`https://open\.feishu\.cn/open-apis/bot/v2/hook/[A-Za-z0-9._~-]+`),
	regexp.MustCompile(`(?i)(authorization:\s*bearer\s+)\S+`),
	regexp.MustCompile(`(?i)\b(bearer\s+)[A-Za-z0-9._\-]+`),
	regexp.MustCompile(`(?i)((?:postgres|postgresql|redis|rediss)://[^:/?#\s]+:)[^@/\s]+(@)`),
	regexp.MustCompile(`(?i)((?:secret|token|password|passwd|webhook|dsn|authorization)[=:]\s*)\S+`),
}

// Redact removes credential material from logs, errors and status text.
func Redact(s string) string {
	if s == "" {
		return s
	}
	for _, name := range secretEnvNames {
		if v := os.Getenv(name); len(v) >= 4 {
			s = strings.ReplaceAll(s, v, redacted)
		}
	}
	s = redactPatterns[0].ReplaceAllString(s, "https://open.feishu.cn/open-apis/bot/v2/hook/"+redacted)
	s = redactPatterns[1].ReplaceAllString(s, "${1}"+redacted)
	s = redactPatterns[2].ReplaceAllString(s, "${1}"+redacted)
	s = redactPatterns[3].ReplaceAllString(s, "${1}"+redacted+"${2}")
	s = redactPatterns[4].ReplaceAllString(s, "${1}"+redacted)
	return s
}

func RedactBytes(p []byte) []byte {
	if len(p) == 0 {
		return p
	}
	return []byte(Redact(string(p)))
}
