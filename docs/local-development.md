# Local development

[Overview](../readme.md) · [Architecture](architecture.md) · [Known issues](KNOWN_ISSUES.md)

Run all commands from the repository root.

## Prerequisites
- **Go 1.23.8+** (`notification-svc` requires `1.23.8`)
- **Make** and **Goose** (`goose` migration CLI)
- Local/isolated instances of **PostgreSQL**, **Redis** (with DB 0 keyspace expiration enabled), **MinIO**, **NATS** (with `-js` JetStream), and **Consul**.
  - You can start the infrastructure using [docker-compose-dev.yaml](../docker-compose-dev.yaml) (Postgres `5432`, Redis `6379`, MinIO `9000`/`9001`, NATS `4222`/`8222`, Consul `8500`).
  - [init/](../init/) automatically creates the 4 databases: `user_svc`, `photo_svc`, `transaction_svc`, `notification_svc`.
- For face matching, run the external [ai-yourmoments](https://github.com/hervibest/ai-yourmoments) service.

> **Use an isolated NATS broker.** Starting `photo-svc` or `notification-svc` deletes and recreates JetStream streams ([YM-001](KNOWN_ISSUES.md#ym-001-stream-deletion-on-startup)).

---

## 1. Create `.env` files

```sh
cp -n .env.example .env
for service in user-svc photo-svc upload-svc transaction-svc; do
  cp -n "$service/.env.example" "$service/.env"
done
```

Important config notes:
- **Root `.env`**: Used by `Makefile` for migrations. Set `MIGRATIONS_DIR=db/migrations` and `USER_DB_URL`, `PHOTO_DB_URL`, `TRANSACTION_DB_URL`, `NOTIFICATION_DB_URL`.
- **Service `.env` files**: Set `ENVIRONMENT=local` and distinct HTTP/gRPC ports.
- **`notification-svc/.env`**: No `.env.example` exists—create it manually with `ENVIRONMENT`, `LOG_LEVEL`, `TZ`, `DB_*`, `REDIS_*`, `NATS_HOST`, `NATS_PORT`.
- **MinIO env var gotcha**: `user-svc/.env.example` and `upload-svc/.env.example` list `MINIO_TICKETS_BUCKET`, but the code actually reads `MINIO_BUCKET` (and `MINIO_PUBLIC_BUCKET` in `user-svc`).
- **Firebase**: Place `serviceAccountKey.json` in `user-svc/` and `notification-svc/` (gitignored via `*.json`).
- **Midtrans**: Use sandbox keys (`MIDTRANS_DEV_SERVER_KEY`). See [YM-003](KNOWN_ISSUES.md#ym-003-midtrans-environment-mismatch).

### Settings that must match across services
- `ACCESS_TOKEN_SECRET` and Redis connection (`user-svc`, `photo-svc`, `transaction-svc`).
- `CONSUL_ADDR`, `USER_SVC_NAME`, `PHOTO_SVC_NAME` (must match registered gRPC service names).
- `NATS_HOST` / `NATS_PORT` and `MINIO_HOST` / `MINIO_PORT` / `MINIO_BUCKET`.

---

## 2. Run migrations

```sh
make user-svc-migrate-up
make photo-svc-migrate-up
make transaction-svc-migrate-up
make notification-svc-migrate-up
```

---

## 3. Start services (in order)

Run each in its own terminal. Start **Notification before User** and **Photo before Upload** so streams exist before consumers subscribe:

```sh
make start-notification-worker
make start-user-svc
make start-photo-svc
make start-transaction-svc
make start-upload-svc
```

---

## 4. Verify setup

```sh
curl --fail --show-error "$USER_URL/health/"
curl --fail --show-error "$PHOTO_URL/api/"
```

Run `user-svc` auth unit tests:

```sh
(cd user-svc && go test ./test/unit/usecase/auth)
```

---

## Trace a failed workflow

| Problem | Check first | Check next |
| --- | --- | --- |
| Login works, but creator/wallet route fails | Check `photo_svc.creators` for `user_id` | Check NATS `user.created` and `creator.created` |
| Upload returns `201`, photo never shows in Explore | Check MinIO object & `photo_svc.photos` | Check `AI.*.PROCESS` / `ai.*` events and `user_similar_photos` |
| Match exists, no push notification | Check `notification_svc.user_devices` & Redis `fcm_tokens:<userId>` | Check `PHOTO_STREAM` (was it deleted on restart?) & FCM logs |
| Preview works, v2 checkout fails | Check photo `status` & discount rules | Re-run preview; check if another order reserved the photo |
| Checkout returns `202` | Keep `transaction_id` and inspect `transactions` row | Check Midtrans connectivity / `midtrans:recovery` Redis stream |
| Order expired, photo still `IN_TRANSACTION` | Check `transactions.status` & `internal_status` | Check `transaction.canceled` event and Photo consumer logs |
| Paid in Midtrans, buyer doesn't own photo | Check `transactions` and `transaction_wallets` | Check `transaction.settled` publish logs and `photo_svc.photos` |
