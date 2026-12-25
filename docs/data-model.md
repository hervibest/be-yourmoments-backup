# Data model

[Overview](../readme.md) · [Business flows](business-flows.md) · [Events](events.md)

Each service has its own PostgreSQL database. Foreign keys only exist *within* a single database; cross-service IDs (like `user_id` or `creator_id`) are logical references.

## 1. User & Notification databases

| Database | Tables | Purpose |
| --- | --- | --- |
| `user_svc` | `users`, `user_profiles`, `user_images` | Account info (`has_facecam`), profile bio/nickname, profile & cover images (`PROFILE`, `COVER`). |
| `user_svc` | `email_verifications`, `reset_passwords` | Keyed by `email`; checked against 15-minute expiry. |
| `user_svc` | `social_medias`, `user_social_links` | Profile social links. |
| `notification_svc` | `user_devices` | Unique `(user_id, device_token)` with `platform` (`ANDROID`, `IOS`, `WEB`). |

**How IDs link across databases:**
`user_svc.users.id` → `photo_svc.creators.user_id` (unique) → `transaction_svc.wallets.creator_id` (unique).

---

## 2. Photo database (`photo_svc`)

```mermaid
erDiagram
    creators ||--o{ photos : uploads
    creators ||--o{ creator_discounts : defines
    bulk_photos o|--o{ photos : groups
    photos ||--o{ photo_details : has_files
    photos ||--o{ user_similar_photos : matched_to
```

| Table | Key columns | Notes |
| --- | --- | --- |
| `creators` | `id`, `user_id` (unique), `rating`, `rating_count` | One per user. |
| `photos` | `id`, `creator_id`, `owned_by_user_id`, `price`, `status`, `bulk_photo_id` | `status`: `AVAILABLE` → `IN_TRANSACTION` → `SOLD` (or back to `AVAILABLE` on cancel). |
| `photo_details` | `photo_id`, `file_key`, `type`, `url` | Stores file variants (`COMPRESSED`, `ISYOU`, `YOU`, `COLLECTION`). |
| `user_similar_photos` | PK `(photo_id, user_id)`, `similarity` (1–9), `is_cart`, `is_wishlist`, `is_favorite` | Links a matched buyer to a photo. |
| `facecams` | `id`, `user_id`, `file_key`, `is_processed` | Buyer face reference for AI matching (not for sale). |
| `creator_discounts` | `creator_id`, `min_quantity`, `discount_type` (`FLAT`/`PERCENT`), `value`, `is_active` | Active quantity-based discount rules. |

*(Note: `upload-svc/db/migrations/` contains older SQL files, but `upload-svc` does not connect to Postgres at runtime—it publishes metadata to `photo-svc`.)*

### Quick check: Why can't a buyer see or buy a photo?

Run on `photo_svc`:

```sql
\set photo_id '01ARZ3NDEKTSV4RRFFQ69G5FAV'
\set buyer_id '01ARZ3NDEKTSV4RRFFQ69G5FAW'
SELECT p.id, p.status, p.owned_by_user_id, p.creator_id,
       m.similarity, m.is_cart, m.is_wishlist, m.is_favorite
FROM photos p
LEFT JOIN user_similar_photos m
  ON m.photo_id = p.id AND m.user_id = :'buyer_id'
WHERE p.id = :'photo_id';
```

- No row → photo doesn't exist in `photo_svc`.
- `similarity` is `NULL` → buyer has no AI match for this photo.
- `status != 'AVAILABLE'` or `owned_by_user_id IS NOT NULL` → already reserved or sold.

---

## 3. Transaction database (`transaction_svc`)

```mermaid
erDiagram
    transactions ||--|{ transaction_details : per_creator
    transaction_details ||--|{ transaction_items : line_items
    transaction_details ||--o| transaction_wallets : credits
    transaction_details ||--o| creator_reviews : reviewed_by
    wallets ||--o{ transaction_wallets : receives
    wallets ||--o{ bank_wallets : linked_banks
    banks ||--o{ bank_wallets : bank_info
    wallets ||--o{ withdrawals : payouts
    bank_wallets ||--o{ withdrawals : destination
```

| Table | Key columns | Notes |
| --- | --- | --- |
| `transactions` | `id` (UUID), `user_id`, `status`, `internal_status`, `amount`, `snap_token`, `external_settlement_at` | One row per checkout order. |
| `transaction_details` | `id`, `transaction_id`, `creator_id`, `subtotal_price`, `is_reviewed` | One row per seller in the order. |
| `transaction_items` | `transaction_detail_id`, `photo_id`, `price`, `discount`, `final_price` | Snapshot of prices at purchase time. |
| `wallets` | `id`, `creator_id` (unique), `balance` | Creator's current withdrawable balance. |
| `transaction_wallets` | `wallet_id`, `transaction_detail_id` (unique), `amount` | Credit ledger (one per settled creator detail). |
| `banks` / `bank_wallets` | `bank_code`, `account_number`, `full_name` | Supported banks and creator's saved bank accounts. |
| `withdrawals` | `wallet_id`, `bank_wallet_id`, `amount`, `status` | Deducts `wallets.balance` immediately on `PENDING`. |
| `creator_reviews` | `transaction_detail_id` (unique), `creator_id`, `user_id`, `rating` (1–5), `comment` | One review per creator detail. |

### Quick check: Reconcile one order

Run on `transaction_svc` to compare line-item totals against creator wallet credits:

```sql
\set order_id '00000000-0000-4000-8000-000000000001'
SELECT t.status, t.internal_status, d.id AS detail_id, d.creator_id,
       d.subtotal_price, items.item_total, w.amount AS credited
FROM transactions t
JOIN transaction_details d ON d.transaction_id = t.id
LEFT JOIN LATERAL (
    SELECT SUM(i.final_price) AS item_total
    FROM transaction_items i
    WHERE i.transaction_detail_id = d.id
) items ON true
LEFT JOIN transaction_wallets w ON w.transaction_detail_id = d.id
WHERE t.id = :'order_id';
```

- Before payment: `credited` is `NULL`.
- After settlement: `subtotal_price`, `item_total`, and `credited` should all match.
