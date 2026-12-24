import test from "node:test";
import assert from "node:assert/strict";
import { redact } from "../src/redact.js";

test("redact removes webhook URLs, tokens and configured secrets", () => {
  const hook =
    "https://open.feishu.cn/open-apis/bot/v2/hook/" + "liveSecretHook";
  process.env.FEISHU_WEBHOOK = hook;
  process.env.FEISHU_WEBHOOK_SECRET = "super-secret-sign";
  const out = redact(
    `webhook=${hook} sign=super-secret-sign Authorization: Bearer tenant-token-value`,
  );
  assert.equal(out.includes("liveSecretHook"), false);
  assert.equal(out.includes("super-secret-sign"), false);
  assert.equal(out.includes("tenant-token-value"), false);
  assert.match(out, /\[REDACTED\]/);
});
