# Events (NATS JetStream & Redis)

[Overview](../readme.md) · [Architecture](architecture.md) · [Business flows](business-flows.md)

Use this page when an HTTP request succeeds (`200`/`201`) but the downstream effect didn't happen. Subject names are **case-sensitive** (AI requests are UPPERCASE; everything else is lowercase).

> **Warning — Startup stream deletion ([YM-001](KNOWN_ISSUES.md#ym-001-stream-deletion-on-startup)):**
> - `photo-svc` deletes and recreates `AI_SIMILAR_STREAM` on startup.
> - `notification-svc` deletes and recreates `PHOTO_STREAM` on startup (which also wipes `user-svc`'s `photo.persist.facecam` consumer).
> Always use an isolated NATS broker in development.

## All JetStream events

### 1. Accounts, creators & reviews

| Stream | Subject | Publisher → Consumer | Key ID |
| --- | --- | --- | --- |
| `USER_STREAM` | `user.created` | User → Photo | `user_id` (creates creator) |
| `CREATOR_STREAM` | `creator.created` | Photo → Transaction | `creator_id` (creates wallet) |
| `USER_DEVICE_STREAM` | `user.device.created` | User → Notification | `user_id`, `platform` |
| `CREATOR_REVIEW_STREAM` | `creator.review.updated` | Transaction → Photo | `creator_id` (updates rating) |

### 2. Uploads & AI matching

| Flow | Upload → Photo (`UPLOAD_PHOTO_STREAM`) | Upload → AI | AI → Photo (`AI_SIMILAR_STREAM`) |
| --- | --- | --- | --- |
| **Single photo** | `upload.single.photo`, `upload.update.photo` | `AI.PHOTO.PROCESS` | `ai.single.photo` |
| **Bulk photos** | `upload.bulk.photo` | `AI.BULK_PHOTO.PROCESS` | `ai.bulk.photo` |
| **Facecam** | `upload.single.facecam` | `AI.FACECAM.PROCESS` | `ai.single.facecam` |

### 3. After AI matching (`PHOTO_STREAM`)

| Subject | Publisher → Consumer | What it does |
| --- | --- | --- |
| `photo.persist.facecam` | Photo → User | Sets `users.has_facecam = true` |
| `photo.single.photo` | Photo → Notification | Sends push to matched users |
| `photo.single.facecam` | Photo → Notification | Sends match count push to buyer |
| `photo.bulk` | Photo → Notification | Sends per-user match count pushes |

### 4. Payments (`TRANSACTION_STREAM`)

| Subject | Publisher → Consumer | What it does |
| --- | --- | --- |
| `transaction.settled` | Transaction → Photo | Sets `owned_by_user_id` and `status = 'SOLD'` |
| `transaction.canceled` | Transaction → Photo | Releases photos back to `status = 'AVAILABLE'` |

Both payment events use the same payload (note: **no `transaction_id`**):

```json
{
  "user_id": "01ARZ3NDEKTSV4RRFFQ69G5FAW",
  "photo_ids": ["01ARZ3NDEKTSV4RRFFQ69G5FAV"]
}
```

## Redis events (`transaction-svc`)

- **Payment expiration**: Transaction sets key `task:<transaction-id>:expire` with TTL `TRANSACTION_EXPIRATION_TTL` (default `60`s). Its subscriber listens to `__keyevent@0__:expired` to expire unpaid orders. Redis DB 0 must have keyspace expiration notifications enabled (`notify-keyspace-events Ex`).
- **Midtrans circuit breaker**: Uses Redis stream `midtrans:recovery` to retry Snap token creation if the circuit breaker opens.

## Delivery & debugging tips

- Main Photo and Notification consumers use explicit acks, `AckWait: 30s`, backoff `[1s, 5s, 10s]`, and `MaxDeliver: 5`.
- Before replaying any event, check the target database first so you don't double-credit a wallet or overwrite ownership.
- Read-only NATS CLI commands to inspect a stream without consuming messages:

```sh
nats stream info UPLOAD_PHOTO_STREAM
nats consumer list UPLOAD_PHOTO_STREAM
nats consumer info UPLOAD_PHOTO_STREAM upload_single_photo_consumer
```
