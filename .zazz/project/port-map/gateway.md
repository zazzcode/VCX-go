# Port map — `gateway`

The 26 rows of [the `gateway` specification](../services/gateway.md#7-scenarios--26), each placed in a Go file and function. How to read it: [the port map's README](README.md#2-how-to-read-a-row).

## Contents

- [1. Packages](#1-packages)
- [2. Rows](#2-rows)
- [3. Counts](#3-counts)
- [4. For the owner](#4-for-the-owner)

## 1. Packages

Module `gateway/`.

| Package | Files | What they hold |
| --- | --- | --- |
| `cmd/gateway` | `main.go` | `main`: configuration, the clients, the GraphQL server, the routes, the listener |
| `server` | `server.go`, `graphql.go`, `batch.go`, `headers.go`, `graphql_strict.go`, `server_strict.go` | The HTTP listener; the GraphQL server and its settings; the batched transport; the header middleware; the hardened values, each in a file of its own |
| `graph` | `resolver.go`, `accounts.go`, `trading.go`, `notifications.go`, `errors.go`, `who_am_i.go`, `gift_order.go`, `check_account.go` | The resolvers' code, by domain: the safe side in the domain files, each vulnerable resolver in a file of its own. gqlgen's `schema.resolvers.go` and `go-only.resolvers.go` hold one-line methods that call these, so its regenerated files carry no logic and no marker |
| `graph/generated` | gqlgen's | Generated, committed |
| `rest` | `auth.go`, `profile.go`, `documents.go`, `admin.go`, `continue.go`, `status.go`, `markets.go`, `announcements.go`, `ratelimit.go`, the pass-through files by domain | The REST handlers, the safe side: the gateway's own and the pass-throughs; the rate limiter, keyed by `remoteKey` on the connection's address |
| `rest` | `public.go`, `docs.go`, `redirect.go`, `debug.go`, `summary.go`, `issue_token.go`, `remember.go`, `update_preferences_form.go`, `revoke_sessions.go`, `users_html.go`, `upload_legacy.go`, `document_file_view.go`, `announcement_html.go`, `forwarded_key.go` | The twins, each in a file of its own ([the README, §2](README.md#2-how-to-read-a-row)): `public.go` holds the three public handlers, `docs.go` the two documentation ones, `forwarded_key.go` the key read from the forwarded header |
| `rest/templates` | `status.html`, `directory.html`, `users.html` | `html/template` files |
| `clients` | `dial.go`, `dial_verified.go`, `graph_call.go`, `rest_call.go` | The three gRPC clients; `dialVerified`, for `accounts` and `trading`, in a file of its own; the two call helpers, `GraphCall` and `RestCall` (the specification's `graphCall` and `restCall`, exported because `graph` and `rest` call them), each in a file of its own |

A setting's **hardened twin** is a second value of the same setting, built only by the scenario test, which starts a second gateway with it ([002d §6](../../specifications/002d-gateway/03-criteria-and-tests.md)). It is never on in the lab.

## 2. Rows

| ID | Sink: file · function | Counterparts: file · function | Span | 2025 | Note |
| --- | --- | --- | --- | --- | --- |
| GQL-001 | `gateway/server/graphql.go` · `defaultSettings` (introspection and the playground for any caller) | `gateway/server/graphql_strict.go` · `strictSettings` | set ✓ | A02 → **A01** | CWE-200 is A01's in 2025 |
| GQL-002 | `gateway/server/graphql.go` · `defaultSettings` (no complexity limit, no depth rule) | `gateway/server/graphql_strict.go` · `strictSettings` | set ✓ | A02 · kept | |
| GQL-003 | `gateway/server/batch.go` · `(batchTransport).Do` | `gateway/server/graphql_strict.go` · `strictSettings` (the array refused, aliases capped) | set ✓ | A07 ✓ | |
| GQL-004 | `gateway/server/graphql.go` · `presentError`, `recoverPanic` | `gateway/server/graphql_strict.go` · `strictSettings` (gqlgen's default presenter, the detail logged) | set ✓ | A02 → **A10** | CWE-209 is A10's in 2025 (B1) |
| GQL-005 | `gateway/graph/who_am_i.go` · `(*Resolver).whoAmI` | `gateway/graph/accounts.go` · `(*Resolver).me` | rpc ✓ | A01 ✓ | The hash crosses from `accounts.WhoAmI`'s reply |
| GQL-006 | `gateway/graph/gift_order.go` · `(*Resolver).giftOrder` | `gateway/graph/trading.go` · `(*Resolver).placeOrder` | rpc ✓ | A01 ✓ | `trading.PlaceOrder` honours `owner_id` only with `x-internal-token` |
| CONFIG-001 | `gateway/rest/public.go` · `publicTicker` | `gateway/rest/markets.go` · `partnerTicker` | fn ✓ | A02 ✓ | |
| CONFIG-002 | `gateway/server/server.go` · `publicMux` (no header middleware) | `gateway/server/headers.go` · `secureHeaders`, on `gateway/rest/status.go` · `status` | set ✓ | A02 → **A06** | CWE-693 is A06's in 2025 |
| CONFIG-003 | `gateway/rest/docs.go` · `docs`, `docsJSON` | `gateway/rest/admin.go` · `adminOpenAPI` | set ✓ | A02 → **A01** | CWE-200 is A01's in 2025 |
| CONFIG-004 | `gateway/rest/debug.go` · `debugInfo`; `import _ "net/http/pprof"` in `gateway/server/server.go` | `gateway/rest/admin.go` · `diagnostics` | fn ✓ | A02 → **A10** | CWE-215 is A10's in 2025 |
| REDIR-001 | `gateway/rest/redirect.go` · `redirect` | `gateway/rest/continue.go` · `continueTo`, `continueAllowlisted` | fn ✓ | A01 ✓ | |
| XSS-003 | `gateway/rest/public.go` · `publicStatus` | `gateway/rest/status.go` · `status` | fn ✓ | A05 ✓ | The same handler as `CONFIG-002`'s route |
| XSS-002 | `gateway/rest/document_file_view.go` · `documentFileView` | `gateway/rest/documents.go` · `documentView` | store, rpc ✓ | A05 ✓ | The type stored at upload, answered by `accounts.DocumentFileView` |
| XSS-004 | `gateway/rest/users_html.go` · `usersHTML` | `gateway/rest/admin.go` · `directoryHTML` | store, rpc ✓ | A05 ✓ | The display name stored by `accounts`, read by `ListUsers` |
| COOKIE-001 | `gateway/rest/issue_token.go` · `issueToken` | `gateway/rest/auth.go` · `signIn` | fn ✓ | A02 ✓ | |
| COOKIE-002 | `gateway/rest/remember.go` · `remember` | `gateway/rest/auth.go` · `createSession` | fn ✓ | A02 → **A01** | CWE-1275 is A01's in 2025 |
| COOKIE-003 | `gateway/rest/update_preferences_form.go` · `updatePreferencesForm` | `gateway/rest/profile.go` · `updatePreferencesJSON`, `updatePreferencesChecked` | logic ✓ | A02 → **A01** | CWE-352 is A01's in 2025 |
| INFO-002 | `gateway/rest/public.go` · `publicDiagnostics` | `gateway/rest/markets.go` · `ticker` | fn ✓ | A02 → **A10** | CWE-209 is A10's in 2025 (B1) |
| GRPC-003 | `gateway/clients/rest_call.go` · `RestCall`, called by every pass-through in `gateway/rest/` | `gateway/clients/graph_call.go` · `GraphCall` (the allowlist) | svc ✓ | A01 → **A06** | CWE-807 is A06's in 2025 |
| GRPC-007 | `gateway/clients/graph_call.go` · `GraphCall`, called by every resolver in `gateway/graph/` | `gateway/clients/rest_call.go` · `RestCall` (the request's context) | svc ✓ | A02 · kept | |
| TLS-001 | `gateway/clients/dial.go` · `dialNotifications` | `gateway/clients/dial_verified.go` · `dialVerified`, for `accounts` and `trading` | set ✓ | A04 → **A07** | CWE-295 is A07's in 2025 |
| ERR-002 | `gateway/rest/revoke_sessions.go` · `revokeSessions` | `gateway/rest/admin.go` · `diagnostics` | fn ✓ | A01 (A10) · kept | CWE-670 is unlisted; A01 against A10 stays the owner's (A5) |
| SHARED-001 | `gateway/rest/summary.go` · `(*summary).ServeHTTP` (the claims on the shared value's field) | `gateway/graph/accounts.go` · `(*Resolver).me` (the claims in the request's context) | svc ✓ | A06 · kept | `Me` is called through `RestCall` (A13) |
| ACCESS-011 | `gateway/rest/forwarded_key.go` · `forwardedKey`, used by `gateway/graph/check_account.go` · `(*Resolver).checkAccount` | `gateway/rest/ratelimit.go` · `remoteKey`, used by `(*Resolver).requestPasswordReset` | fn ✓ | A07 · kept | The span is the key function's: it reads the header and returns the key |
| RES-003 | `gateway/server/server.go` · `Run` (`http.ListenAndServe`) | `gateway/server/server_strict.go` · `strictServer` (the four timeouts) | set ✓ | A02 · kept | |
| RES-004 | `gateway/rest/upload_legacy.go` · `uploadLegacy` | `gateway/rest/documents.go` · `uploadChecked` | fn ✓ | A02 · kept | Every other route goes through `http.MaxBytesReader` |

## 3. Counts

From the [specification's §3](../services/gateway.md#3-its-own-endpoints): **15 vulnerable** — 8 own routes, 3 Go-only own routes (`/debug/pprof/` among them), `giftOrder` and the 3 routes marked G in `accounts` — and **14 safe**, its own endpoints. **0.93 safe for every vulnerable one.** Settings and helpers: `GQL-001` to `GQL-004`, `GRPC-003`, `GRPC-007`, `TLS-001`, `RES-003`.

## 4. For the owner

- **The ratio is below one** (A15): the counterparts of the gateway's rows do their work in a service and count there. No row is moved.
- **Ten rows move**, the most of any service: four to A01 (CWE-200 twice, CWE-352, CWE-1275), three to A10 (CWE-209 twice, CWE-215), two to A06 (CWE-693, CWE-807) and one to A07 (CWE-295). Most were A05:2021 rows that the proposal mapped to A02:2025; OWASP 2025 lists their CWEs elsewhere.
