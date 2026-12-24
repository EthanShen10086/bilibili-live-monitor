import test from "node:test";
import assert from "node:assert/strict";
import { redact } from "../src/redact.js";

test("redact removes webhook URLs, tokens and configured secrets", () => {
  process.env.FEISHU_WEBHOOK =
    "https://open.feishu.cn/open-apis/bot/v2/hook/live-secret-hook";
  process.env.FEISHU_WEBHOOK_SECRET = "super-secret-sign";
  const out = redact(
    "webhook=https://open.feishu.cn/open-apis/bot/v2/hook/live-secret-hook sign=super-secret-sign Authorization: Bearer tenant-token-value",
  );
  assert.equal(out.includes("live-secret-hook"), false);
  assert.equal(out.includes("super-secret-sign"), false);
  assert.equal(out.includes("tenant-token-value"), false);
  assert.match(out, /\[REDACTED\]/);
});
