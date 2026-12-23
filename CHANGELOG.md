# Changelog

All notable changes to this module. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and the module follows [Semantic Versioning](https://semver.org/).

## 0.1.12 — 2026-12-23

Verified against node **0.1.17** (API 1.1.0 / protocol 3.4.0). No library change.

- `SpecNode` is **0.1.17** (node 0.1.17: a smaller ledger for operators — reward receipts are built on demand instead of stored, and the old rows are removed in the background; the API answers are identical byte for byte, API 1.1.0 and the wire protocol are unchanged).

## 0.1.11 — 2026-12-22

Verified against node **0.1.16** (API 1.1.0 / protocol 3.4.0).

- **Fixed: `FormatJNZ` printed `-0 JNZ`.** A negative amount that is zero after the cut (`"-0.001"` with `Decimals: 2`, or `"-0"`) now prints `0 JNZ`. Amounts that are not zero keep their sign.
- **Shared formatting vectors.** `amount-format-vectors.json` from the conformance repository is vendored and tested: 45 formatting cases, 12 inputs that must be rejected (a negative `Decimals` still means none in Go, `NoDecimals`), 8 parsing cases. All five SDKs print the same strings.

## 0.1.10 — 2026-12-10

Verified against node **0.1.16** (API 1.1.0 / protocol 3.4.0). No library change.

- Docs only: the README describes the network as a permissionless Layer-1.

## 0.1.9 — 2026-12-06

Verified against node **0.1.16** (API 1.1.0 / protocol 3.4.0). No library change.

- `SpecNode` is **0.1.16** (node 0.1.16: reliability release for operators — the embedded database repairs itself and keeps a daily snapshot, a validator that falls behind catches up; API 1.1.0 and the wire protocol are unchanged, so nothing changes for applications).

## 0.1.8 — 2026-11-25

Verified against node **0.1.15** (API 1.1.0 / protocol 3.4.0). No library change.

- `SpecNode` is **0.1.15** (node 0.1.15: consensus safety release, vote lock active from block #357,023; API 1.1.0 unchanged, wire protocol 3.4.0 until that block and 3.5.0 from it. The SDK speaks HTTP only, so nothing changes for applications).

## 0.1.7 — 2026-11-19

- **New example `examples/offline`**: sign a transfer offline and broadcast it later — read the network id and nonce online, sign with the key offline, then send the signed body with `SendRawTransaction` and check the returned hash against the one computed offline. Contributed by @boxi-rgb (#6, #8). No library change.

## 0.1.6 — 2026-11-15

- **Typed JSON-RPC wrappers on `rpc.Methods`** for the methods that needed the raw `Call`: `GetToken`, `ListTokens`, `GetTokenBalances`, `GetTokenHolders` (new models `TokenView` and `TokenBalance`; token amounts are integer token units as `*big.Int`, not JNZ), `GetTransactionsByAddress` (`AddressTransactions`: page + pending), `SendRawTransaction`, `ListMethods` (`RPCMethodSpec`) and `GetGenesis` (the genesis document as `json.RawMessage`, like `client.Genesis`). Contributed by @genda-benjamin (#4).

## 0.1.5 — 2026-11-13

No API change. `SpecNode` is **0.1.14** (node 0.1.14: supply endpoints `/api/v1/supply`, `/supply/total`, `/supply/circulating`, and circulating supply counted the standard way; API 1.1.0 / protocol 3.4.0 unchanged, rolling upgrade).

## 0.1.4 — 2026-11-11

No API change. `SpecNode` is **0.1.13** (node hardening release after a full review: a peer is counted only under the key it proved in the handshake, a next-slot vote no longer discards the current slot, one reward transaction per block, format checks at intake, rate limit on `/rpc/ws`; API 1.1.0 / protocol 3.4.0 unchanged, rolling upgrade).

## 0.1.3 — 2026-11-11

Reliability fixes from a code review. Node pin unchanged (**0.1.12**, API 1.1.0 / protocol 3.4.0). No API change.

- **`client.WaitForFinality` over REST survives a dropped poll.** One transport error while polling (the transaction was already accepted) used to surface as a network error — which a caller can mistake for a failed send and resend. The REST branch now retries until the deadline, like the JSON-RPC branch.
- **WebSocket, resume after a reconnect.** A `newBlocks` stream now resumes right after the last block it delivered. It used to re-send the original `fromHeight`, so the node replayed every block again (thousands of duplicates on a long-lived stream), and a stream without `fromHeight` silently skipped the blocks committed during the outage. Blocks are delivered exactly once by height.
- **WebSocket, a failed resubscribe is retried.** A subscription whose re-creation failed (the socket dropped again, a call timed out) was removed for good with an `"error"` event as the only trace. It now stays registered and is re-created on the next attempt.

## 0.1.2 — 2026-11-09

No API change. `SpecNode` is **0.1.12** (node critical fix F-058: GraalVM native nodes could not sync across a block carrying a token transaction, fixed in 0.1.12 with a build-time guard; API 1.1.0 / protocol 3.4.0 unchanged).

- README: install with `go get github.com/janzeerorg/janzeer-sdk-go/...@v0.1.2` (or `go mod tidy` after importing) — `go get` of
  the root module alone leaves the `client` package's WebSocket dependency out of `go.sum`, and the first `go run` fails.

## 0.1.1 — 2026-11-01

No API change. `SpecNode` is **0.1.11** (node maintenance release: the `jz` command-line client ships in the node bundle;
`GET /info/version` now returns `version`, `apiVersion` and `protocolVersion` like `/info`; API 1.1.0 / protocol 3.4.0 unchanged).

## 0.1.0 — 2026-10-28

- `examples/watchblocks`: a `SubscribeNewBlocks` example that prints each finalized block's height, hash and
  transaction count.

First tagged version, for node 0.1.10 (API 1.1.0, protocol 3.4.0); the source has been public since 2026-10-01 and was
verified against every node release from 0.1.0 to 0.1.10.

- `janzeer`: BIP39 mnemonics, Janzeer seed and `m/0/0/0` derivation, addresses with the EIP-55 display form,
  RFC-6979 low-S signatures; exact amounts; builders for transfers, validator registration and exit and JZT-1 token
  operations; typed errors and result models.
- `client`: REST client. `rpc`: JSON-RPC over HTTP (with batches) and over WebSocket with `newBlocks` and
  `addressActivity` subscriptions and automatic resubscription; `WaitForFinality`.
- `vault`: PBKDF2-HMAC-SHA256 (250,000 rounds) + AES-256-GCM, interoperable with the other SDKs.
- Conformance: all vectors (format v2) and the 14-step end-to-end flow.
