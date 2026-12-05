# Port map — `accounts`

The 31 rows of [the `accounts` specification](../services/accounts.md#7-scenarios--31), each placed in a Go file and function. How to read it: [the port map's README](README.md#2-how-to-read-a-row).

## Contents

- [1. Packages](#1-packages)
- [2. Rows](#2-rows)
- [3. Counts](#3-counts)
- [4. For the owner](#4-for-the-owner)

## 1. Packages

Module `accounts/`. Every handler is a method of `*api.Server`, named as its RPC.

| Package | Files | What they hold |
| --- | --- | --- |
| `cmd/accounts` | `main.go` | `main`: configuration, the MongoDB client, `server.New`, the listeners |
| `internal/server` | `server.go`, `listen.go` | The gRPC server: options, both interceptor chains, gateway-only methods; the TLS listener and the cleartext one |
| `internal/api` | `auth.go`, `session.go`, `users.go`, `profile.go`, `preferences.go`, `documents.go`, `avatar.go`, `lab.go` | One handler per RPC, by domain: the safe side |
| `internal/api` | `who_am_i.go`, `decode_token.go`, `quick_sign_in.go`, `sign_out_legacy.go`, `check_account.go`, `sign_up.go`, `recover_password.go`, `refresh.go`, `issue_token.go`, `login.go`, `find_users.go`, `filter_users.go`, `find_users_by_name.go`, `update_preferences_all.go`, `user_preferences.go`, `create_user_account.go`, `patch_profile.go`, `me.go`, `update_display_name.go`, `users_all.go`, `update_notification_settings.go`, `document_file.go`, `upload_document_legacy.go`, `import_avatar.go` | The twins, each in a file of its own, named for its operation ([the README, §2](README.md#2-how-to-read-a-row)) |
| `internal/store` | `users.go`, `sessions.go`, `documents.go`, `failures.go` | Collections through `mongo-driver/v2`; sign-in failures and the lockout |
| `internal/query` | `form.go` | A query string's bracket keys read into a filter |
| `internal/tokens` | `legacy.go` | The legacy guard: its key function and its secret |
| `internal/sessions` | `cookie.go`, `decode_remember.go` | The `vcx_remember` cookie's value: written, verified and read in `cookie.go`; decoded without the check in a file of its own |
| `internal/passwords` | `scrypt.go` | `scrypt` hashes, and reading a legacy `$sha1$` hash at sign-in |
| `internal/settings` | `defaults.go`, `merge.go` | The notification settings' defaults, and `Clone`, a copy of them, in `defaults.go`; `Merge`, into the defaults themselves, in a file of its own |
| `internal/logattr` | `secret.go` | A `slog.LogValuer` that writes a secret as `[redacted]` |
| `internal/seed` | `seed.go` | The fake data of the specification's §3 |

## 2. Rows

| ID | Sink: file · function | Counterparts: file · function | Span | 2025 | Note |
| --- | --- | --- | --- | --- | --- |
| AUTH-001 | `accounts/internal/tokens/legacy.go` · `(*Legacy).keyFunc`, called by `accounts/internal/api/who_am_i.go` · `(*Server).WhoAmI` | `accounts/internal/api/users.go` · `(*Server).CurrentUser` (`me`, verified by `internal/rpcauth/token.go` · `(*Verifier).Verify`, HS256); `accounts/internal/api/session.go` · `(*Server).SessionInfo` (RS256) | svc ✓ | A04 ✓ | Each counterpart pins the method of the key it holds (A16, [002a D-12](../../specifications/002a-accounts/02-decisions-and-rules.md#d-12--auth-001s-counterparts)) |
| AUTH-002 | `accounts/internal/api/decode_token.go` · `(*Server).DecodeToken` | `accounts/internal/api/session.go` · `(*Server).Introspect` | fn ✓ | A04 ✓ | `Introspect` behind `POST /api/v1/auth/introspect`, added to the specification's §4 by this map |
| AUTH-003 | `accounts/internal/api/quick_sign_in.go` · `(*Server).QuickSignIn` | `accounts/internal/api/auth.go` · `(*Server).SignIn` → `accounts/internal/store/failures.go` · `(*Store).RecordFailure` | logic ✓ | A07 ✓ | |
| AUTH-004 | `accounts/internal/api/sign_out_legacy.go` · `(*Server).SignOutLegacy` | `accounts/internal/api/session.go` · `(*Server).SignOut` | logic ✓ | A07 ✓ | |
| AUTH-005 | `accounts/internal/api/check_account.go` · `(*Server).CheckAccount` | `accounts/internal/api/auth.go` · `(*Server).RequestPasswordReset` | logic ✓ | A07 · kept | |
| CRYPTO-001 | `accounts/internal/api/sign_up.go` · `(*Server).SignUp` | `accounts/internal/api/users.go` · `(*Server).CreateUser` → `accounts/internal/passwords/scrypt.go` · `Hash` | fn ✓ | A04 ✓ | |
| CRYPTO-002 | `accounts/internal/api/recover_password.go` · `(*Server).RecoverPassword` | `accounts/internal/api/users.go` · `(*Server).ResetPassword` | fn ✓ | A04 ✓ | |
| CRYPTO-003 | `accounts/internal/tokens/legacy.go` · `(*Legacy).secret`, which returns `legacySecret` when `VCX_LEGACY_JWT_SECRET` is unset | `internal/labconfig/config.go` · `Load`, which refuses a missing secret (behind `me`) | fn ✓ | A04 → **A07** | CWE-798 is A07's in 2025 |
| DESER-001 | `accounts/internal/sessions/decode_remember.go` · `decodeRemember`, called by `accounts/internal/api/refresh.go` · `(*Server).Refresh` | `accounts/internal/api/session.go` · `(*Server).Resume` → `accounts/internal/sessions/cookie.go` · `verifyRemember` | svc ✓ | A08 ✓ | |
| INFO-001 | `accounts/internal/api/issue_token.go` · `(*Server).IssueToken`; `accounts/internal/api/quick_sign_in.go` · `(*Server).QuickSignIn` | `accounts/internal/api/auth.go` · `(*Server).SignIn` with `accounts/internal/logattr/secret.go` · `Secret.LogValue` | fn ✓ | A09 ✓ | One marker in each function |
| GQL-007 | `accounts/internal/server/server.go` · `gatewayOnly` (empty); second site `notifications/internal/server/server.go` · `gatewayOnly` | `trading/internal/server/server.go` · `gatewayOnly`, enforced by `internal/rpcauth/internal.go` · `InternalToken` | set, direct ✓ | A02 → **A07** | CWE-306 is A07's in 2025. Catalogued once, here (A4) |
| MONGO-001 | `accounts/internal/api/login.go` · `(*Server).Login` | `accounts/internal/api/auth.go` · `(*Server).SignIn` | fn ✓ | A05 · kept | |
| MONGO-002 | `accounts/internal/api/find_users.go` · `(*Server).FindUsers` | `accounts/internal/api/users.go` · `(*Server).SearchUsers` | fn ✓ | A05 · kept | |
| MONGO-003 | `accounts/internal/query/form.go` · `FromForm`, called by `accounts/internal/api/filter_users.go` · `(*Server).FilterUsers` | `accounts/internal/api/users.go` · `(*Server).SearchUsers` | svc ✓ | A05 · kept | |
| MONGO-004 | `accounts/internal/api/find_users_by_name.go` · `(*Server).FindUsersByName` | `accounts/internal/api/users.go` · `(*Server).ListUsers` | fn ✓ | A05 · kept | |
| MONGO-005 | `accounts/internal/api/find_users.go` · `(*Server).FindUsers` | `accounts/internal/api/users.go` · `(*Server).ListUsers` | fn ✓ | A05 · kept | The same handler as `MONGO-002`, a second marker |
| MONGO-006 | `accounts/internal/api/update_preferences_all.go` · `(*Server).UpdatePreferencesAll` | `accounts/internal/api/preferences.go` · `(*Server).UpdatePreferences` | fn ✓ | A05 → **A08** | CWE-915 is A08's in 2025 |
| ACCESS-001 | `accounts/internal/api/user_preferences.go` · `(*Server).UserPreferences` | `accounts/internal/api/users.go` · `(*Server).CurrentUser`, `(*Server).GetUser` | logic ✓ | A01 ✓ | |
| ACCESS-003 | `accounts/internal/api/create_user_account.go` · `(*Server).CreateUserAccount` | `accounts/internal/api/users.go` · `(*Server).CreateUser` | logic ✓ | A01 ✓ | |
| ACCESS-004 | `accounts/internal/api/patch_profile.go` · `(*Server).PatchProfile` | `accounts/internal/api/profile.go` · `(*Server).ReplaceProfile` | fn ✓ | A01 → **A08** | CWE-915 is A08's in 2025 |
| ACCESS-005 | `accounts/internal/api/me.go` · `(*Server).Me` | `accounts/internal/api/users.go` · `(*Server).CurrentUser` | fn ✓ | A01 → **A06** | CWE-807 is A06's in 2025 |
| RES-001 | `accounts/internal/api/users_all.go` · `(*Server).UsersAll` | `accounts/internal/api/users.go` · `(*Server).ListUsers` | fn ✓ | A02 · kept | |
| RE-001 | `accounts/internal/api/update_display_name.go` · `(*Server).UpdateDisplayName` | `accounts/internal/api/profile.go` · `(*Server).UpdateProfile` | fn ✓ | A05 · kept | |
| SHARED-002 | `accounts/internal/settings/merge.go` · `Merge`, called by `accounts/internal/api/update_notification_settings.go` · `(*Server).UpdateNotificationSettings` | `accounts/internal/api/preferences.go` · `(*Server).ImportSettings` → `accounts/internal/settings/defaults.go` · `Clone` | svc ✓ | A08 · kept | `Merge` writes into the package-level map |
| FS-001 | `accounts/internal/api/document_file.go` · `(*Server).DocumentFile` | `accounts/internal/api/documents.go` · `(*Server).DocumentByName` | fn ✓ | A01 ✓ | |
| FS-002 | `accounts/internal/api/upload_document_legacy.go` · `(*Server).UploadDocumentLegacy` | `accounts/internal/api/documents.go` · `(*Server).UploadDocument` | fn ✓ | A01 ✓ | |
| FS-003 | `accounts/internal/api/upload_document_legacy.go` · `(*Server).UploadDocumentLegacy` | `accounts/internal/api/documents.go` · `(*Server).UploadDocumentChecked` | logic ✓ | A06 ✓ | |
| SSRF-002 | `accounts/internal/api/import_avatar.go` · `(*Server).ImportAvatar` | `accounts/internal/api/avatar.go` · `(*Server).FetchAvatar` → `internal/labnet/client.go` · `Guarded` | fn ✓ | A01 ✓ | |
| GRPC-005 | `accounts/internal/server/server.go` · `New` (`grpc.MaxRecvMsgSize(1 << 30)`) | `trading/internal/server/server.go` · `New`; `notifications/internal/server/server.go` · `New` (the defaults) | set ✓ | A02 · kept | |
| TLS-003 | `accounts/internal/server/listen.go` · `ListenPlain` | `trading/internal/server/listen.go` · `Listen` (one listener) | set, direct ✓ | A04 ✓ | The launcher's probe moves to it in Step 3 (B5) |
| TLS-005 | `accounts/internal/server/listen.go` · `tlsConfig` (`MinVersion: tls.VersionTLS10`) | `internal/labtls/server.go` · `ServerConfig` (`tls.VersionTLS13`) | set ✓ | A04 ✓ | |

## 3. Counts

From the operations of the [specification's §4 and §5](../services/accounts.md#4-client-facing-operations-and-their-rpcs), one handler each: **24 vulnerable** — 14 GraphQL, 9 REST, the `Me` RPC — and **43 safe** — 22 GraphQL, 21 REST. **1.79 safe for every vulnerable one.** Settings: `GQL-007`, `GRPC-005`, `TLS-003`, `TLS-005`. The three routes marked G count in the gateway.

The safe count is one higher than the provisional one: `POST /api/v1/auth/introspect`, which VCX-nestjs's gateway serves and which is `AUTH-002`'s counterpart, was missing from the specification's §4.

## 4. For the owner

- **`ACCESS-004` and `MONGO-006` move to A08** with CWE-915 (mass assignment is an integrity failure in 2025), and **`ACCESS-005` to A06** with CWE-807. The proposal's values (A01, and A05 for `MONGO-006`) remain the category of what is gained, which a write-up can name beside the 2025 one.
- **The five `MONGO` rows keep A05**: OWASP 2025 lists no NoSQL CWE (CWE-943), and Injection is the category of the technique.
