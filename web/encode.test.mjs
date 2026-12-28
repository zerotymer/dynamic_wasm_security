import assert from "node:assert/strict";
import test from "node:test";
import { encodeInput } from "./encode.mjs";
import vectors from "../vectors.json" with { type: "json" };

for (const vector of vectors) {
  test("ABI input for " + vector.fields[3], () => {
    const encoded = encodeInput(vector.fields);
    assert.equal(Buffer.from(encoded).toString("hex"), vector.input_hex);
  });
}

test("UTF-8 byte limit includes all length prefixes", () => {
  const fields = Array(11).fill("");
  fields[0] = "가".repeat(5446) + "aa";
  const bytes = encodeInput(fields);
  assert.equal(bytes.length, 16384);
  assert.equal(new DataView(bytes.buffer).getUint32(0), 16340);
  fields[0] += "x";
  assert.throws(() => encodeInput(fields), RangeError);
});

test("reject malformed text and missing fields", () => {
  assert.throws(() => encodeInput(Array(11).fill("\uD800")), TypeError);
  assert.throws(() => encodeInput([]), TypeError);
});
