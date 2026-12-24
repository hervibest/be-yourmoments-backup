# YourMoments backend

Creators upload photos. People use face matching to find photos of themselves, save favorites and buy selected images. Five Go services handle accounts, uploads, discovery, payments and push notifications. [The AI service](https://github.com/hervibest/ai-yourmoments) runs separately.

## Start here

| I want to… | Read |
| --- | --- |
| Understand how services exchange data | [Architecture](docs/architecture.md) |
| Trace an upload, discount or purchase | [Business flows](docs/business-flows.md) |
| Integrate a client or compare checkout versions | [HTTP API and request examples](docs/http-api.md) |
| Follow a message from publisher to consumer | [Event reference](docs/events.md) |
| Inspect database relationships and reconcile an order | [Data model and SQL checks](docs/data-model.md) |
| Run services from source | [Local development](docs/local-development.md) |
| Review open risks and proposed fixes | [Known issues](docs/KNOWN_ISSUES.md) |
| Investigate a missing match, payment or notification | [Troubleshooting](docs/local-development.md#trace-a-failed-workflow) |

For a first walkthrough, follow the [four-photo purchase](docs/business-flows.md#how-discounts-work) from discount calculation to [reconciling an order](docs/data-model.md#quick-check-reconcile-one-order).

> **Before starting services**, use an isolated JetStream broker. Photo and Notification startup can [delete streams and pending messages](docs/events.md).

## Service map

| Service | Responsibilities | Entry point |
| --- | --- | --- |
| [User](user-svc/internal/usecase/) | Registration, login, profiles and device registration | [Web](user-svc/cmd/web/main.go) |
| [Upload](upload-svc/internal/usecase/) | Original files, compression and AI processing requests | [Web](upload-svc/cmd/web/main.go) |
| [Photo](photo-svc/internal/usecase/) | Photo metadata, matches, cart, creator discounts, pricing and ownership | [Web](photo-svc/cmd/web/main.go) |
| [Transaction](transaction-svc/internal/usecase/) | Payments, expiration, wallets, withdrawals and reviews | [Web](transaction-svc/cmd/web/main.go) |
| [Notification](notification-svc/internal/usecase/) | Device tokens and Firebase push delivery | [Worker](notification-svc/cmd/worker/main.go) |

For deployment work, see the [CI/CD guide](CI_CD_README.md) and [deployment checklist](DEPLOYMENT_CHECKLIST.md).
