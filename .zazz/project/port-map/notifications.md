# Port map — `notifications`

The 17 rows of [the `notifications` specification](../services/notifications.md#7-scenarios--17), each placed in a Go file and function. How to read it: [the port map's README](README.md#2-how-to-read-a-row).

## Contents

- [1. Packages](#1-packages)
- [2. Rows](#2-rows)
- [3. Counts](#3-counts)
- [4. For the owner](#4-for-the-owner)

## 1. Packages

Module `notifications/`. Every handler is a method of `*api.Server`, named as its RPC.

| Package | Files | What they hold |
| --- | --- | --- |
| `cmd/notifications` | `main.go` | `main`: configuration, the SQLite store, the key material, `server.New` |
| `internal/server` | `server.go`, `token.go`, `keys.go` | The gRPC server: options, interceptor chains, gateway-only methods, reflection; this service's own internal-token interceptor; loading the key material |
| `internal/api` | `alerts.go`, `webhooks.go`, `settings.go`, `announcements.go`, `imports.go`, `lab.go` | One handler per RPC, by domain: the safe side |
| `internal/api` | `alerts_of.go`, `announcement_html.go`, `create_labeled_alert.go`, `create_smart_alert.go`, `evaluate_alerts.go`, `fetch_alert_feed.go`, `fetch_alerts.go`, `import_alerts_gzip.go`, `ping_webhook.go`, `send_announcement.go`, `set_webhook_secret.go`, `test_webhook.go` | The twins, each in a file of its own ([the README, §2](README.md#2-how-to-read-a-row)): `evaluate_alerts.go` holds `EvaluateAlerts`, which runs a smart alert's stored expression (`DESER-002`'s sink) |
| `internal/store` | `alerts.go`, `deliveries.go`, `settings.go`, `announcements.go` | SQLite in memory |
| `internal/delivery` | `client.go`, `retry.go`, `guard.go`, `feed.go`, `counter.go` | Sending a webhook; counting attempts; checking a host; reading an alert feed; the counter behind a `sync.Mutex`, in a file of its own |
| `internal/rules` | `expr.go`, `run.go` | Running a smart alert's expression: `RunOnPrice`, with an environment of the price alone, in `expr.go`; `Run`, with one that holds the alert's store, in a file of its own |
| `internal/pages` | `announcement.go`, `text.go` | An announcement as a page: `HTML` in `announcement.go`; `Text` in a file of its own |
| `internal/seed` | `seed.go` | The fake data of the specification's §3 |
| `deploy/` | `ca.pem`, `server.pem`, `server-key.pem` | Not Go: the committed key material `TLS-002` falls back to |

## 2. Rows

| ID | Sink: file · function | Counterparts: file · function | Span | 2025 | Note |
| --- | --- | --- | --- | --- | --- |
| SSRF-001 | `notifications/internal/delivery/client.go` · `(*Client).Post`, called by `notifications/internal/api/test_webhook.go` · `(*Server).TestWebhook` | `notifications/internal/api/settings.go` · `(*Server).RegisterWebhook`, `(*Server).SetWebhookUrl` | svc ✓ | A01 ✓ | |
| SSRF-003 | `notifications/internal/api/fetch_alerts.go` · `(*Server).FetchAlerts` | `notifications/internal/api/imports.go` · `(*Server).ImportAlertsFromUrl` | fn ✓ | A01 ✓ | |
| OS-001 | `notifications/internal/api/send_announcement.go` · `(*Server).SendAnnouncement` | `notifications/internal/api/announcements.go` · `(*Server).BroadcastAnnouncement` | fn ✓ | A05 ✓ | |
| OS-002 | `notifications/internal/api/ping_webhook.go` · `(*Server).PingWebhook` | `notifications/internal/api/webhooks.go` · `(*Server).PreviewWebhook` | fn ✓ | A05 ✓ | |
| DESER-002 | `notifications/internal/rules/run.go` · `Run`, called by `notifications/internal/api/evaluate_alerts.go` · `(*Server).EvaluateAlerts` on the expression `notifications/internal/api/create_smart_alert.go` · `(*Server).CreateSmartAlert` stored | `notifications/internal/api/alerts.go` · `(*Server).CreateRuleAlert`; `notifications/internal/rules/expr.go` · `RunOnPrice` | store ✓ | A05 ✓ | Written by one request, run by another |
| DESER-003 | `notifications/internal/api/send_announcement.go` · `(*Server).SendAnnouncement` | `notifications/internal/api/announcements.go` · `(*Server).BroadcastAnnouncement` | fn ✓ | A05 · kept | The same handler as `OS-001`, a second marker |
| XSS-001 | `notifications/internal/pages/text.go` · `Text`, called by `notifications/internal/api/announcement_html.go` · `(*Server).AnnouncementHtml`; the bytes written as `text/html` by `gateway/rest/announcement_html.go` · `announcementHTML` | `notifications/internal/pages/announcement.go` · `HTML`, called by `(*Server).AnnouncementPage`; the CSP added by `gateway/rest/announcements.go` · `announcementPage` | store, rpc ✓ | A05 ✓ | The one HTTP-response row kept in a service (ADR-011) |
| INJECT-002 | `notifications/internal/api/create_labeled_alert.go` · `(*Server).CreateLabeledAlert` | `notifications/internal/api/alerts.go` · `(*Server).CreateAlert` | fn ✓ | A09 ✓ | |
| ACCESS-006 | `notifications/internal/api/alerts_of.go` · `(*Server).AlertsOf` | `notifications/internal/api/alerts.go` · `(*Server).MyAlerts` | logic ✓ | A01 ✓ | |
| SHARED-003 | `notifications/internal/delivery/retry.go` · `retry` (the package-level map), started by `notifications/internal/api/test_webhook.go` · `(*Server).TestWebhook` | `notifications/internal/delivery/counter.go` · `(*Counter).Add`, used by `(*Server).PreviewWebhook` | logic ✓ | A10 → **A06** | CWE-362 is A06's in 2025 |
| CRYPTO-004 | `notifications/internal/server/token.go` · `internalToken` | `internal/rpcauth/internal.go` · `InternalToken`, on `accounts` and `trading` | fn ✓ | A04 · kept | |
| CRYPTO-005 | `notifications/internal/api/set_webhook_secret.go` · `(*Server).SetWebhookSecret` | `notifications/internal/api/settings.go` · `(*Server).RotateWebhookSecret` | fn ✓ | A04 ✓ | |
| SSRF-004 | `notifications/internal/delivery/feed.go` · `Fetch`, after `notifications/internal/delivery/guard.go` · `checkHost`; called by `notifications/internal/api/fetch_alert_feed.go` · `(*Server).FetchAlertFeed` | `notifications/internal/api/webhooks.go` · `(*Server).PreviewWebhook` → `internal/labnet/dialer.go` · `control` | svc ✓ | A01 · kept | The check and the dial in two files |
| RES-005 | `notifications/internal/api/import_alerts_gzip.go` · `(*Server).ImportAlertsGzip` | `notifications/internal/api/imports.go` · `(*Server).ImportAlertsGzipLimited` | fn ✓ | A02 · kept | |
| GRPC-001 | `notifications/internal/server/server.go` · `New` (`reflection.Register`) | `accounts/internal/server/server.go` · `New`; `trading/internal/server/server.go` · `New` | set, direct ✓ | A02 → **A01** | CWE-200 is A01's in 2025 |
| GRPC-008 | `notifications/internal/api/create_labeled_alert.go` · `(*Server).CreateLabeledAlert`, with no recovery in `notifications/internal/server/server.go` · `New` | `notifications/internal/api/alerts.go` · `(*Server).CreateAlert`; `internal/rpcauth/recover.go` · `Recover`, on the other two | fn ✓ | A10 ✓ | The same handler as `INJECT-002`, a second marker |
| TLS-002 | `notifications/internal/server/keys.go` · `loadKeys`, falling back to `notifications/deploy/` | `internal/labtls/load.go` · `FromLauncher`, which refuses to start without the run's material | set ✓ | A04 ✓ | |

## 3. Counts

From the operations of the [specification's §4 and §5](../services/notifications.md#4-client-facing-operations-and-their-rpcs), one handler each: **11 vulnerable** — 5 GraphQL, 2 Go-only GraphQL, 3 REST, 1 Go-only REST — and **27 safe** — 16 GraphQL, 1 Go-only GraphQL, 9 REST, 1 Go-only REST. **2.45 safe for every vulnerable one.** Settings and interceptors: `GRPC-001`, `GRPC-008`'s missing recovery, `CRYPTO-004`, `TLS-002`; `SHARED-003` shares `testWebhook` with `SSRF-001`.

## 4. For the owner

- **`SHARED-003` moves to A06** with CWE-362, the category of `LOGIC-005`'s race too. The proposal put it in A10 for the way it ends (a fatal error no `recover` catches); its write-up can say so.
- **`GRPC-001` moves to A01** with CWE-200, as `GQL-001` and `CONFIG-003` do.
