# Architecture

[Overview](../readme.md) · [Business flows](business-flows.md) · [Local development](local-development.md)

This page explains what each service does, how they talk to each other, and where data lives.

## The 5 services

| Service | Port (dev) | What it owns | Talks to |
| --- | --- | --- | --- |
| **User** (`user-svc`) | `8003` | Accounts, login/JWT, profiles, chat (Firestore), device registration | Postgres, Redis, MinIO, Firebase, NATS, Consul |
| **Upload** (`upload-svc`) | `8002` | Receiving photo/facecam uploads, compressing single photos, sending AI jobs | MinIO, NATS, Consul, User (gRPC), Photo (gRPC) |
| **Photo** (`photo-svc`) | `8001` | Photo metadata, face matches, explore/cart/wishlist, creator discounts, pricing & reservation | Postgres, Redis, MinIO, NATS, Consul, User (gRPC) |
| **Transaction** (`transaction-svc`) | `8005` | Orders, Midtrans payments, expiration, creator wallets, withdrawals, reviews | Postgres, Redis, NATS, Consul, Midtrans, User (gRPC), Photo (gRPC) |
| **Notification** (`notification-svc`) | `8004` (worker) | Storing device tokens and sending push notifications via Firebase (FCM) | Postgres, Redis, NATS, Firebase |

- **External AI service** ([ai-yourmoments](https://github.com/hervibest/ai-yourmoments)): Runs separately. Reads jobs from NATS and publishes face-match results back to NATS.

```mermaid
flowchart LR
    Client -->|HTTP| User
    Client -->|HTTP| Upload
    Client -->|HTTP| Photo
    Client -->|HTTP| Transaction

    Upload -->|Files| MinIO[(MinIO)]
    Upload -->|Metadata & AI jobs| NATS[(NATS JetStream)]
    NATS -->|AI jobs| AI[External AI]
    AI -->|Match results| NATS
    NATS -->|Metadata, matches, payments| Photo

    Transaction -->|gRPC: price & reserve| Photo
    Transaction -->|Snap / Core API| Midtrans
    Midtrans -->|Webhook| Transaction
    Transaction -->|Payment results| NATS

    User -->|Devices| NATS
    Photo -->|Match alerts| NATS
    NATS -->|Devices & alerts| Notification
    Notification --> FCM[Firebase Cloud Messaging]
```

## How services communicate

1. **HTTP (Fiber)** — Used by clients to talk to `user-svc`, `upload-svc`, `photo-svc`, and `transaction-svc`.
2. **gRPC + Consul** — Used when a service needs an immediate answer (for example, `transaction-svc` asking `photo-svc` to calculate prices and reserve photos). Each web service registers `<SERVICE_NAME>-http` and `<SERVICE_NAME>-grpc` in Consul on startup.
3. **NATS JetStream** — Used for background work that happens after an HTTP response (creating a creator/wallet, saving uploaded photo metadata, AI matching, updating photo ownership, sending push notifications). See [events.md](events.md).
4. **Redis** — Shared cache and coordination:
   - Auth tokens, revoked JWTs, and cached user data (`user-svc`, `photo-svc`, `transaction-svc`).
   - FCM device token sets (`fcm_tokens:<userId>`).
   - Payment expiration timers (`task:<transactionId>:expire` via Redis keyspace events on DB 0) and Midtrans recovery stream (`midtrans:recovery`).

## Where data lives

Each service owns its own PostgreSQL database (no cross-database transactions):

- `user_svc` — users, profiles, social links, verification/reset tokens.
- `photo_svc` — creators, photos, file details, facecams, matches, discounts.
- `transaction_svc` — orders, items, wallets, bank accounts, withdrawals, reviews.
- `notification_svc` — registered user devices.
- **MinIO** — actual image files (originals, compressed copies, facecams, profile/cover images).

> **Important:** Because each service commits to its own database independently, a step can succeed in one service while the next async step is still pending or failed. Always check which step already succeeded before retrying a request.

## Background workers inside web services

Stopping a web process also stops its background consumers:

- `user-svc` runs the `photo.persist.facecam` consumer.
- `photo-svc` runs consumers for uploads, AI results, transactions, user creation, and creator reviews.
- `transaction-svc` runs the `creator.created` consumer, Redis expiration subscriber, and a `gocron` reconciliation job (every 100s).
- `notification-svc` is a dedicated worker process with no HTTP server.

## Shared protobufs

Protobuf definitions live in [pb/](../pb/). Running `make proto` compiles them. Each web service points to its own `./pb` copy via a Go `replace` directive in `go.mod`, so after changing a `.proto` file, make sure both caller and server copies stay in sync.
