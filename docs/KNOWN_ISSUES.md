# Known issues

[Overview](../readme.md)

Verified from source code review. Each item lists the impact, where it happens, and how to fix/verify it.

| ID | Issue | Service(s) | Status |
| --- | --- | --- | --- |
| YM-001 | [Startup deletes JetStream streams](#ym-001-stream-deletion-on-startup) | Photo, Notification, Transaction | Fixed |
| YM-002 | [Concurrent buyers can reserve the same photo](#ym-002-concurrent-photo-reservations) | Photo, Transaction | Fixed |
| YM-003 | [Production Midtrans config still uses Sandbox](#ym-003-midtrans-environment-mismatch) | Transaction | Open |
| YM-004 | [Photo file endpoint has no authentication](#ym-004-unauthenticated-photo-file-endpoint) | Photo | Fixed |
| YM-005 | [Withdrawal wallet lock has a SQL typo (`FOR UDPATE`)](#ym-005-withdrawal-wallet-lock-sql-typo) | Transaction | Open |

---

## YM-001 Stream deletion on startup

- **Impact:** Restarting `photo-svc` or `notification-svc` deletes queued messages and consumer offsets (`AI_SIMILAR_STREAM` and `PHOTO_STREAM`, which also breaks `user-svc`'s facecam consumer).
- **Where:** [photo-svc/cmd/web/main.go](../photo-svc/cmd/web/main.go) (`DeleteAISimilarStream`) and [notification-svc/cmd/worker/main.go](../notification-svc/cmd/worker/main.go) (`DeletePhotoStream`).
- **Fix:** Remove stream deletion from startup; only create missing streams and preserve existing durable consumers.
- **Done when:** Restarting either service twice against a broker with pending messages preserves all messages and consumer progress.

## YM-002 Concurrent photo reservations

- **Impact:** Two buyers can reserve the same photo at the same time and both proceed to payment.
- **Where:** `GetSimilarPhotosByIDs` in [photo_repository.go](../photo-svc/internal/repository/photo_repository.go) has `FOR UPDATE` commented out, and `UpdatePhotoStatusesByIDs` filters only by `id`.
- **Fix:** Guard reservation updates with `WHERE id = ANY(...) AND status = 'AVAILABLE' AND owned_by_user_id IS NULL`, verify affected row count equals requested distinct IDs, and roll back on mismatch.
- **Done when:** A concurrent integration test with two buyers against the same photo lets exactly one succeed.

## YM-003 Midtrans environment mismatch

- **Impact:** Even with `ENVIRONMENT=production` and `MIDTRANS_PROD_SERVER_KEY`, both Snap and Core API clients send requests to `midtrans.Sandbox`.
- **Where:** `NewMidtransClient` in [midtrans_config.go](../transaction-svc/internal/config/midtrans_config.go).
- **Fix:** Pick `midtrans.Production` alongside `MIDTRANS_PROD_SERVER_KEY`, and fail fast at startup if the environment is unknown or the key is empty.
- **Done when:** Unit tests verify local/dev → Sandbox, production → Production, and invalid/missing config → startup error.

## YM-004 Unauthenticated photo file endpoint

- **Impact:** Anyone with a `fileKey` can download objects from `GET /api/photo/` without authenticating, and responses set a public 1-hour cache header.
- **Where:** [photo_route.go](../photo-svc/internal/delivery/http/route/photo_route.go) (`SetupPhotoRoute`) and [photo_controller.go](../photo-svc/internal/delivery/http/controller/photo_controller.go) (`GetPhotoFile`).
- **Fix (applied):** `GET /api/photo/` now serves only keys registered in `photo_details` as `ISYOU`/`YOU` previews (others → `404`, malformed keys → `400`). Paid originals are served via authenticated `GET /api/photo/download/:photoId`, which returns a 5-minute MinIO presigned URL to the owner or creator only, with `Cache-Control: private, no-store`.
- **Done when:** Integration tests confirm unauthenticated requests for private originals return `401`/`403`/`404`.

## YM-005 Withdrawal wallet lock SQL typo

- **Impact:** Creating a withdrawal with row locking enabled (`forUpdate = true`) generates invalid SQL (`FOR UDPATE`), causing a database syntax error.
- **Where:** `wallet_repository.go` in [transaction-svc/internal/repository/wallet_repository.go](../transaction-svc/internal/repository/wallet_repository.go).
- **Fix:** Change `" FOR UDPATE"` to `" FOR UPDATE"`.
- **Done when:** A withdrawal integration test succeeds and serializes concurrent withdrawals against the same wallet without allowing a negative balance.
