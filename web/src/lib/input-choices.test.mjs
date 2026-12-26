import * as lists from "./input-choices.ts";
import assert from "node:assert/strict";
import test from "node:test";

const { modelServerChoices, toInputChoices, ...shared } = lists;
const values = (list) => toInputChoices(list).map((c) => c.value);

test("strings become choices; empty and repeated values are dropped", () => {
  assert.deepEqual(toInputChoices(["a", "", { value: "a", label: "again" }, "b"]), [{ value: "a" }, { value: "b" }]);
  assert.deepEqual(toInputChoices(undefined), []);
});

test("no list repeats a value or offers 0, which many fields read as no limit", () => {
  for (const [name, list] of Object.entries(shared)) {
    assert.ok(Array.isArray(list) && list.length > 0, name);
    assert.equal(values(list).length, list.length, name);
    assert.ok(!values(list).includes("0"), name);
  }
});

test("number lists hold whole numbers inside the limits their fields state", () => {
  const between = (list, min, max) => {
    for (const v of values(list)) assert.ok(/^\d+$/.test(v) && Number(v) >= min && Number(v) <= max, v);
  };
  between(shared.CONTEXT_WINDOWS_K, 1, 1000);
  between(shared.ANSWER_TOKENS, 1, 1_000_000);
  between(shared.PER_SECOND, 1, 1000);
  between(shared.PER_MINUTE, 1, 10_000);
  between(shared.MCP_TIMEOUTS, 5, 600);
  between(shared.REQUEST_TIMEOUTS_MS, 1, 120_000);
  between(shared.TASK_TIMEOUTS_MIN, 1, 1440);
  between(shared.HEARTBEATS_MIN, 10, 1440);
  between(shared.PARALLEL, 1, 10);
  between(shared.LOOP_TURNS, 1, 1000);
  between(shared.WRAPUP_TURNS, 1, 100);
  between(shared.RUN_SECONDS, 1, 86_400);
  between(shared.INTERVAL_SECONDS, 1, 86_400);
  between(shared.WAIT_SECONDS, 5, 600);
  between(shared.DIGEST_MINUTES, 1, 1440);
  between(shared.SUMMARY_LENGTHS, 0, 4000);
  between(shared.ASSET_COUNTS, 0, 50);
});

test("proxies and model servers are addresses of this computer and carry no login", () => {
  const urls = [...values(shared.LOCAL_PROXIES), ...["ollama", "openai"].flatMap((f) => values(modelServerChoices(f)))];
  for (const u of urls) {
    const url = new URL(u);
    assert.ok(["127.0.0.1", "host.docker.internal"].includes(url.hostname), u);
    assert.equal(url.username + url.password, "", u);
  }
});

test("model servers end at /v1 and are offered only for the formats that speak to them", () => {
  for (const f of ["ollama", "openai"]) for (const u of values(modelServerChoices(f))) assert.match(u, /\/v1$/);
  for (const f of ["anthropic", "openai-responses", "bedrock-gateway"]) assert.deepEqual(modelServerChoices(f), []);
});

test("durations are labelled the same way in every language", () => {
  const label = (list, v) => list.find((c) => c.value === v)?.label;
  assert.equal(label(shared.RUN_SECONDS, "3600"), "1 h");
  assert.equal(label(shared.WAIT_SECONDS, "30"), undefined);
  assert.equal(label(shared.WAIT_SECONDS, "120"), "2 min");
  assert.equal(label(shared.REQUEST_TIMEOUTS_MS, "5000"), "5 s");
  assert.equal(label(shared.TASK_TIMEOUTS_MIN, "1440"), "24 h");
});
