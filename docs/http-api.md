# HTTP API guide

[Overview](../readme.md) · [Business flows](business-flows.md) · [Local development](local-development.md)

Each web service listens on its own base URL:
- `USER_URL` (e.g. `http://localhost:8003`)
- `UPLOAD_URL` (e.g. `http://localhost:8002/api/upload` — **includes** `ENDPOINT_PREFIX`)
- `PHOTO_URL` (e.g. `http://localhost:8001`)
- `TRANSACTION_URL` (e.g. `http://localhost:8005`)

For authenticated routes, pass `Authorization: Bearer <access_token>`.

---

## Step 1: Register & log in (`user-svc`)

Auth routes use `/api/user`; authenticated user/profile/chat routes use `/api/users`.

| Method & Path | Body / Purpose |
| --- | --- |
| `POST /api/user/register/email` | `username` (max 10), `email`, `password`, `birth_date` (`YYYY-MM-DD`) |
| `POST /api/user/register/phone` | `username`, `phone_number` (10–15), `password`, `birth_date` |
| `POST /api/user/register/google` | `token`, `device_token`, `platform` |
| `POST /api/user/request-resend-email` | `email` |
| `POST /api/user/verify/:token` | `email` |
| `POST /api/user/login` | `multiple_param` (email), `password` |
| `POST /api/user/request-access-token` | `refresh_token` |
| `POST /api/user/device-token` *(auth)* | `device_token`, `platform` (`ANDROID` / `IOS` / `WEB`) |
| `DELETE /api/users/logout` *(auth)* | `refresh_token` |
| `POST /api/user/reset-password/request` | `email` → then `/validate` (`email`, `token`) → then `/reset/:token` (`email`, `password`) |

Example login:

```sh
curl -i "$USER_URL/api/user/login" \
  -H 'Content-Type: application/json' \
  --data '{"multiple_param":"buyer@example.test","password":"<dev-password>"}'
```

Read `data.token.access_token` as `BUYER_TOKEN` (use a second account for `CREATOR_TOKEN`).

---

## Step 2: Upload photos or facecam (`upload-svc`)

All upload routes require a Bearer token and a creator record.

| Endpoint | Multipart fields | Notes |
| --- | --- | --- |
| `POST $UPLOAD_URL/single` | `photo`, `price` (opt: `description`, `latitude`, `longitude`) | Returns `201` immediately; compresses in background. |
| `POST $UPLOAD_URL/bulk` | `photo` (repeat per file), `price` (opt: `description`, `latitude`, `longitude`) | Max 1 MB per file (`413` if larger). |
| `POST $UPLOAD_URL/facecam/single` | `facecam` | Upload as the buyer to trigger face matching. |

```sh
curl -i "$UPLOAD_URL/single" \
  -H "Authorization: Bearer $CREATOR_TOKEN" \
  -F 'photo=@./example.jpg' \
  -F 'price=10000' \
  -F 'description=Finish line'
```

---

## Step 3: Explore matches & preview checkout (`photo-svc`)

```sh
# 1. List matched photos (defaults: page=1, size=10)
curl -i "$PHOTO_URL/api/explore/?page=1&size=10" \
  -H "Authorization: Bearer $BUYER_TOKEN"

# 2. Preview price & discounts (read-only, does NOT reserve)
curl -i "$PHOTO_URL/api/checkout/preview" \
  -H "Authorization: Bearer $BUYER_TOKEN" \
  -H 'Content-Type: application/json' \
  --data "{\"photo_ids\":[\"$PHOTO_ID\"]}"
```

Saved lists under `/api/explore` (all require auth):
- `GET /wishlist`, `/favorite`, `/cart` — list items.
- `PATCH /wishlist`, `/favorite`, `/cart` — add (`{"photo_id":"..."}`).
- `DELETE /wishlist/delete`, `/favorite/delete`, `/cart/delete` — remove (`{"photo_id":"..."}`).

---

## Step 4: Create order & check payment (`transaction-svc`)

Use **v2** (`POST /api/v2/transaction/create`) with the quote from Step 3 (omit display-only fields like `your_moments_url` and `created_at`; omit `discount` if there is none):

```json
{
  "items": [
    {
      "photo_id": "01ARZ3NDEKTSV4RRFFQ69G5FAV",
      "creator_id": "01ARZ3NDEKTSV4RRFFQ69G5FAX",
      "title": "Finish line",
      "price": 10000,
      "discount": {
        "id": "01ARZ3NDEKTSV4RRFFQ69G5FAY",
        "amount": 1500,
        "min_quantity": 1,
        "value": 15,
        "discount_type": "PERCENT"
      },
      "final_price": 8500
    }
  ],
  "total_price": 8500,
  "total_discount": 1500
}
```

```sh
curl -i "$TRANSACTION_URL/api/v2/transaction/create" \
  -H "Authorization: Bearer $BUYER_TOKEN" \
  -H 'Content-Type: application/json' \
  --data-binary @checkout.json
```

- **201 Created**: Save `data.transaction_id` and open `snap_token` / `redirect_url`.
- **202 Accepted**: Order was created, but Snap token is missing. Keep `transaction_id` and check status before retrying.
- **400 / Quote rejected**: Re-run preview (prices or availability changed).

Check order status (uses unversioned `/api/transaction`):

```sh
curl -i "$TRANSACTION_URL/api/transaction/$TRANSACTION_ID" \
  -H "Authorization: Bearer $BUYER_TOKEN"
```

Other transaction endpoints:
- `POST /api/transaction/create` — legacy v1 (accepts `photo_ids` only).
- `GET /api/transaction/` — list buyer orders (`order=DESC`, `page=1`, `size=10`).
- `POST /api/webhook/notify` — Midtrans payment callback (no auth; verified via SHA-512 signature).

---

## All other routes

| Service | Prefix | Endpoints |
| --- | --- | --- |
| **User** | `/api/users` | `GET /current`, `GET/PUT /profile`, `PUT /similarity` (1–9), `POST /profile/upload-profile-image`, `POST /profile/upload-profile-cover` |
| **User** | `/api/users` | `GET /dm`, `POST /room`, `GET /token/:uid`, `POST /send-message` |
| **Photo** | `/api/discount` | `GET /`, `GET /:discountId`, `POST /create`, `PUT /activate/:discountId`, `PUT /deactivate/:discountId` |
| **Photo** | `/api/photo` | `GET /` (reads `fileKey`, **no auth middleware** — see [YM-004](KNOWN_ISSUES.md#ym-004-unauthenticated-photo-file-endpoint)) |
| **Transaction** | `/api/wallet` | `GET /`, `GET /transaction/` |
| **Transaction** | `/api/bank` | `GET /`, `GET /:bankId`, `POST /create`, `DELETE /delete/:bankId` |
| **Transaction** | `/api/wallet/bank` | `GET /`, `POST /add`, `DELETE /delete/:bankWalletId` |
| **Transaction** | `/api/withdrawal` | `POST /create` (`bank_wallet_id`, `amount`), `GET /`, `GET /:withdrawalId` |
| **Transaction** | `/api/review` | `POST /create` (`transaction_detail_id`, `rating`, `comment`), `GET /` |
