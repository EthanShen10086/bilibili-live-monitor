const REDACTED = "[REDACTED]";
const secretEnvNames = [
  "FEISHU_WEBHOOK",
  "FEISHU_WEBHOOK_SECRET",
  "FEISHU_APP_ID",
  "FEISHU_APP_SECRET",
  "FEISHU_RECEIVE_ID",
  "BILI_APP_ID",
  "BILI_ACCESS_KEY_ID",
  "BILI_ACCESS_KEY_SECRET",
  "BILI_ANCHOR_CODE",
];

const patterns: Array<[RegExp, string]> = [
  [
    /https:\/\/open\.feishu\.cn\/open-apis\/bot\/v2\/hook\/[A-Za-z0-9._~-]+/g,
    `https://open.feishu.cn/open-apis/bot/v2/hook/${REDACTED}`,
  ],
  [/(authorization:\s*bearer\s+)\S+/gi, `$1${REDACTED}`],
  [/\b(bearer\s+)[A-Za-z0-9._-]+/gi, `$1${REDACTED}`],
  [
    /((?:secret|token|password|passwd|webhook|authorization)[=:]\s*)\S+/gi,
    `$1${REDACTED}`,
  ],
];

export function redact(value: string): string {
  if (!value) return value;
  let out = value;
  for (const name of secretEnvNames) {
    const secret = process.env[name];
    if (secret && secret.length >= 4) out = out.split(secret).join(REDACTED);
  }
  for (const [pattern, replacement] of patterns)
    out = out.replace(pattern, replacement);
  return out;
}

export function redactUnknown(value: unknown): unknown {
  if (typeof value === "string") return redact(value);
  if (Array.isArray(value)) return value.map(redactUnknown);
  if (value && typeof value === "object") {
    const out: Record<string, unknown> = {};
    for (const [k, v] of Object.entries(value as Record<string, unknown>))
      out[k] = redactUnknown(v);
    return out;
  }
  return value;
}
