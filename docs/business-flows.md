# Business flows

[Overview](../readme.md) · [Architecture](architecture.md) · [HTTP API](http-api.md) · [Data model](data-model.md) · [Events](events.md)

This page walks through the 4 core journeys in YourMoments: onboarding, uploading/matching, buying a photo, and creator earnings.

## 1. Account → Creator → Wallet

Every user gets three IDs across three services:

- **User ID** (`user-svc`): Login account and buyer identity.
- **Creator ID** (`photo-svc`): Seller identity for uploading photos and setting discounts.
- **Wallet ID** (`transaction-svc`): Balance that receives sales proceeds.

```mermaid
sequenceDiagram
    participant U as User
    participant J as JetStream
    participant P as Photo
    participant T as Transaction
    participant N as Notification
    U->>J: user.created
    J->>P: Create creator
    P->>J: creator.created
    J->>T: Create wallet
    U->>J: user.device.created
    J->>N: Save device token
```

Because these run asynchronously, a brand-new user can log in before their creator or wallet row finishes creating.

### Auth rules to know
- Email verification and password reset tokens expire **15 minutes** after last update.
- `POST /api/user/login` validates an email in `multiple_param`.
- Refresh tokens are stored in Redis; if a refresh token has under 24 hours left, `/api/user/request-access-token` can issue a new one.
- Logout marks the current access token as revoked in Redis until it naturally expires.

---

## 2. Upload → AI Matching → Push Notification

```mermaid
sequenceDiagram
    actor C as Creator
    participant U as Upload
    participant M as MinIO
    participant J as JetStream
    participant P as Photo
    participant A as External AI
    C->>U: POST /single (multipart)
    U->>M: Save original
    U->>J: upload.single.photo
    U-->>C: 201 Created
    Note over U: Background goroutine
    U->>M: Save compressed copy
    U->>J: upload.update.photo
    U->>J: AI.PHOTO.PROCESS
    J->>P: Save photo & details
    J->>A: Run face matching
    A->>J: ai.single.photo
    J->>P: Save matches (user_similar_photos)
    P->>J: photo.single.photo
```

There are 3 upload types:

| Type | What Upload does | What happens next |
| --- | --- | --- |
| **Single photo** | Saves original, returns `201`, then compresses in a background goroutine and sends `AI.PHOTO.PROCESS`. | AI returns `ai.single.photo`; Photo saves matches and notifies matched users. |
| **Bulk photos** | Saves originals (max 1 MB each), skips compression goroutine, sends `AI.BULK_PHOTO.PROCESS`. | AI returns `ai.bulk.photo`; Photo saves matches and sends aggregated counts per user. |
| **Facecam** | Saves buyer's face image and sends `AI.FACECAM.PROCESS`. | AI returns `ai.single.facecam`; Photo records matches against existing photos and notifies User (`photo.persist.facecam`) + Notification. |

---

## 3. Discovery, Discounts & Checkout

### Discovery
- `GET /api/explore/` shows photos matched to the logged-in user (`user_similar_photos`) that meet their `similarity` threshold (1–9), are **not** uploaded by themselves, and have no owner (`owned_by_user_id IS NULL`).
- Wishlist, favorite, and cart are simple flags on `(photo_id, user_id)`. **Adding to cart does not reserve a photo.**

### How discounts work
1. Group selected photos by seller (`creator_id`).
2. For each seller, pick the **single** active discount rule with the highest `min_quantity` that the buyer meets. Rules do not stack.
3. Apply per photo:
   - `FLAT`: subtract `value` from each photo.
   - `PERCENT`: subtract `price * value / 100` (integer division) from each photo.

**Example:** Creator A gives `1,000` flat off at qty 2, or `15%` off at qty 3. Creator B gives `10%` off at qty 2. Buyer picks 3 photos from A (`10,000`, `12,000`, `10,005`) and 1 from B (`8,000`):

| Seller | Price | Rule | Discount | Final |
| --- | ---: | --- | ---: | ---: |
| A | 10,000 | 15% | 1,500 | 8,500 |
| A | 12,000 | 15% | 1,800 | 10,200 |
| A | 10,005 | 15% | 1,500 *(truncated)* | 8,505 |
| B | 8,000 | None (qty 1) | 0 | 8,000 |
| **Total** | **40,005** | | **4,800** | **35,205** |

If the buyer removes 1 photo from A, A drops to the qty-2 flat rule (`1,000` off each), so you must re-run preview rather than subtracting the removed photo's old price.

### Preview vs. Reserve (v1 vs. v2)
- **Preview** (`POST /api/checkout/preview` on Photo): Read-only quote. Does not lock photos.
- **Checkout v1** (`POST /api/transaction/create`): Sends `photo_ids`; Photo calculates prices and marks photos `IN_TRANSACTION`.
- **Checkout v2** (`POST /api/v2/transaction/create`, recommended): Sends the full preview quote; Photo recalculates and **rejects** if any price/discount changed, otherwise marks photos `IN_TRANSACTION`.

> **Known risk:** Concurrent buyers can currently race on the same photo because `FOR UPDATE` is commented out. See [YM-002](KNOWN_ISSUES.md#ym-002-concurrent-photo-reservations).

---

## 4. Payment, Expiration & Creator Earnings

```mermaid
sequenceDiagram
    actor B as Buyer
    participant P as Photo
    participant T as Transaction
    participant M as Midtrans
    participant J as JetStream
    B->>P: Preview photo IDs
    P-->>B: Quote (items + totals)
    B->>T: POST /api/v2/transaction/create
    T->>P: gRPC CalculatePhotoPriceV2
    P-->>T: Reserved (IN_TRANSACTION)
    T->>T: Save order, details & items
    T->>M: Create Snap token
    T-->>B: 201 (token) or 202 (retry/check)
    M->>T: POST /api/webhook/notify
    alt Paid (capture / settlement)
        T->>J: transaction.settled
        T->>T: Credit creator wallets
        J->>P: Set owner & mark SOLD
    else Failed / Canceled / Expired
        T->>J: transaction.canceled
        J->>P: Release back to AVAILABLE
    end
```

### Payment timers (3 clocks)
1. **Redis TTL**: After creating a Snap token, Transaction sets `task:<txID>:expire` for `TRANSACTION_EXPIRATION_TTL` seconds (default `60`). When it expires, the order is marked `EXPIRED` locally.
2. **Scheduler (`gocron`)**: Runs every **100 seconds**. Expires pending/token-ready orders older than **15 minutes** and polls Midtrans for the rest.
3. **Grace period (5 minutes)**: If an order is already `EXPIRED` locally when Midtrans sends a `settlement` webhook, Transaction checks `settlement_time <= updated_at + 5 minutes`.
   - Within 5 min → marked `SUCCESS` (`EXPIRED_CHECKED_VALID`), ownership + wallet credits proceed.
   - After 5 min → stays `EXPIRED` (`LATE_SETTLEMENT`). Requires manual reconciliation (no auto-refund).

### Earnings, Reviews & Withdrawals
- **Wallet credits**: On settlement, each creator receives their `transaction_details.subtotal_price` in `transaction_wallets` and `wallets.balance`.
- **Reviews**: Buyers can review each creator's `transaction_detail_id` once (`rating` 1–5). Transaction recalculates the creator's average rating and publishes `creator.review.updated` to Photo.
- **Withdrawals**: `POST /api/withdrawal/create` deducts `wallets.balance` immediately and inserts a `PENDING` withdrawal row. (Note: `wallet_repository.go` has a SQL typo in its `FOR UPDATE` clause — see [YM-005](KNOWN_ISSUES.md#ym-005-withdrawal-wallet-lock-sql-typo).)
