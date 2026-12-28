// Fixed input for the WASM ABI and the baseline signing experiment.
export function encodeInput(fields) {
  if (!Array.isArray(fields) || fields.length !== 11) {
    throw new TypeError("expected 11 fields");
  }
  const bytes = new Uint8Array(16 * 1024);
  const view = new DataView(bytes.buffer);
  const encoder = new TextEncoder();
  let offset = 0;
  for (const field of fields) {
    if (typeof field !== "string" || !field.isWellFormed()) {
      throw new TypeError("invalid Unicode field");
    }
    if (offset + 4 > bytes.length) throw new RangeError("oversized message");
    const { read, written } = encoder.encodeInto(field, bytes.subarray(offset + 4));
    if (read !== field.length) throw new RangeError("oversized message");
    view.setUint32(offset, written, false);
    offset += 4 + written;
  }
  return bytes.slice(0, offset);
}
