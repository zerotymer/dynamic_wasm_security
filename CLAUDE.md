# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Status

The first implementation covers Go and browser JavaScript serialization. Read SPEC.md (v0.5) and PROTOCOL.md before changes. Build with `go build ./...`, check with `go vet ./...`, run all tests with `make test`, or run one with `go test ./internal/protocol -run TestVectors`. See README.md for planned components.

Read PROTOCOL.md and vectors.json for the PoC signing profile, serialization, protected route and permission checks. The vectors cover serialization only.

## What this is

A PoC gateway that raises the cost of AI-driven, parallel bulk collection from an admin API by someone holding a *valid* admin account. The research question is how much dynamic WASM adds **over plain request signing**. If it adds nothing measurable, signing alone is preferred. Signing, dummy modules, release rotation, and rate limits must therefore be independently switchable (experiment conditions A–F, §8).

PoC scope: one same-origin JSON list endpoint (PoC: `GET /admin/api/users?page=1`), one action (`Admin.Customer.Read`), synthetic data only. Response filtering and masking are deferred to phase 2.

## Architecture

```text
Admin page → common request interceptor → assigned WASM → browser signing
                                                              ↓ HTTPS
Existing admin API ← gateway verification ← contract store + replay records
```

- **Contract definition vs. instance**: definitions (one per business action, possibly covering several APIs) are shared across users. Each tab gets its own contract IDs bound to its in-memory key pair; together they form the tab's Contract Set.
- **Issuance** (`POST /_contract/issue`): the tab submits a public key; the issuer grants only actions allowed by *both* the existing service's permissions and the user policy (explicit deny wins), then returns a signed manifest with module paths and hashes. Contracts live at most 10 minutes or the remaining session time, whichever is shorter.
- **Request**: WASM serializes the request fields with lengths, in a contract-specific order plus an action code. The common runtime, not the WASM, signs the result. The proof travels in `X-Contract-Grant`, `X-Contract-Id`, `X-Module-Id`, `X-Request-Time`, `X-Request-Nonce`, and `X-Request-Proof`; the original URL and JSON body are unchanged.
- **Verification**: the gateway independently rebuilds the same bytes from stored rules, so browser modules and the gateway must agree byte for byte. The check order is specified in §5.
- **Nightly pipeline**: WASM variants and dummies are pre-built, verified, signed, and rolled out in canary stages as immutable releases. Nothing is built during login or request handling.

## Invariants

- Contracts never expand existing permissions; the existing service keeps doing its own auth and data access checks.
- Authorize from server-side contract records, never from a client-supplied manifest.
- Never pass signing keys or session cookie values to WASM.
- Assume modules and generation rules are public. A valid proof shows use of the registered key, not that the WASM ran or a human acted.
- Nonce registration and rate/concurrency accounting are atomic in storage shared by all gateway instances. Limits are per user + action, across tabs, sessions, and gateways, and are not reset by contract renewal or release rotation.
- The gateway never executes dummies or tries candidate contracts; it looks up exactly one contract per request. Dummies get no callable contract ID or backend path.
- Fail closed: a store outage returns 503 on protected paths while ordinary paths keep working, unclassified admin paths are blocked, and the client never falls back to unsigned requests when a module fails to load.
- Reads may retry once after reissue for `CONTRACT_EXPIRED` or clock synchronization for `CLOCK_SKEW`. Every retry needs a fresh proof.
- The request target forwarded to the backend must be identical to the one verified. Reject duplicate keys, extra parameters, and non-standard path encodings.
- Never log cookies, private keys, raw proofs, or query results.

Error codes are in §6 and acceptance tests in §7. The tests include cases that need two gateway instances running concurrently.
