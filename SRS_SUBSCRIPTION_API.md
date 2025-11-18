## Software Requirements Specification (SRS)

### Document Control

- **Project Name**: Subscription Management API (Context Alarm)
- **Version**: 0.1 Draft
- **Date**: 2025-09-26
- **Owner**: Backend Team
- **Approvers**: [Product, Security]

#### Revision History

| Version | Date       | Author | Changes |
|---------|------------|--------|---------|
| 0.1     | 2025-09-26 | AI     | Initial draft from codebase scan |

---

### 1. Introduction

1.1 Purpose

- This SRS specifies functional and non-functional requirements for the personal subscription management capabilities exposed via the Context Alarm API. It targets backend developers, QA, product managers, and security reviewers.

1.2 Scope

- Manage users’ personal subscriptions (e.g., Netflix, Spotify): create, read, update, delete, and compute stats. Stripe integration supports a separate SaaS “pro plan” for the platform itself.

1.3 Definitions

- Personal Subscription: A user-tracked service subscription they pay externally.
- Pro Plan: Paid plan for Context Alarm, managed via Stripe.

1.4 References

- `SUBSCRIPTION_DATABASE_SETUP.md`
- `GEMINI_SUBSCRIPTION_INTEGRATION.md`

1.5 Overview

- Document covers API interfaces, data model, business rules, NFRs, and operations.

---

### 2. Overall Description

2.1 Product Perspective

- API built with Gin, JWT-based auth middleware (`middleware.RequireAuth()`), MySQL-backed persistence through `db.SubscriptionDB`. Stripe is used for platform billing.

2.2 Product Functions (Summary)

- CRUD for personal subscriptions
- Subscription statistics aggregation
- Lists of valid providers/cycles/statuses
- Stripe checkout, status, cancel/resume, pricing, webhook handling

2.3 User Classes

- End Users (authenticated via JWT)
- Admin/Support (read-only via DB/observability; no special endpoints identified here)

2.4 Operating Environment

- Linux containers, Go runtime, MySQL, Stripe API, JWT auth, HTTP/JSON.

2.5 Constraints

- Environment variables: `STRIPE_SECRET_KEY`, `STRIPE_PRO_PLAN_PRICE_ID`, `STRIPE_WEBHOOK_SECRET`, `GEMINI_API_KEY` (for AI feature).

2.6 Assumptions and Dependencies

- Auth middleware provides `userEmail` to handlers.
- DB schema present for personal subscriptions and users.

2.7 Goals and Non-Goals

- Goals: Track personal subscriptions, compute stats, integrate Stripe for platform billing.
- Non-Goals: Directly manage users’ third-party subscriptions; recurring billing for personal items.

---

### 3. External Interface Requirements

3.1 User Interfaces

- API-first. Frontend not defined here.

3.2 APIs (External)

- Stripe REST and SDK; Gemini Generative AI.

3.3 Software Interfaces

- MySQL via `database/sql`. Environment configuration.

3.4 Communications Interfaces

- HTTPS JSON; JWT bearer in Authorization header.

---

### 4. System Features (Functional Requirements)

4.1 Personal Subscriptions CRUD

- FR-1: Authenticated users can list, create, retrieve, update, delete their personal subscriptions.
- FR-2: Server validates fields and parses date formats for `next_billing_date`.
- FR-3: Only owner (by `userEmail`) can access their subscriptions.

Endpoints (protected by `RequireAuth`):

- GET `/api/subscriptions` → list; response `{ subscriptions: [], count }`
- POST `/api/subscriptions` → create; body `CreateSubscriptionRequest`
- GET `/api/subscriptions/:id` → retrieve one
- PUT `/api/subscriptions/:id` → update; body `UpdateSubscriptionRequest`
- DELETE `/api/subscriptions/:id` → delete
- GET `/api/subscriptions/stats` → aggregated stats
- GET `/api/subscriptions/types` → legacy type-to-features map
- PUT `/api/subscription-features/:name/:feature` → legacy toggle

Alternate route group (same semantics):

- `/api/personal-subscriptions` with GET/POST/GET:id/PUT:id/DELETE:id and `/stats`

Validation rules:

- `subscription_name` required, `provider` required, `monthly_cost >= 0`
- `billing_cycle` in {monthly, quarterly, semi-annually, annually} if provided; default monthly on create
- `status` in {active, paused, cancelled, expired} on update
- `next_billing_date` accepts multiple formats; invalid dates are logged, not fatal

Error handling (representative):

- 401 if not authenticated; 400 on invalid input; 404 when not found; 500 on server/DB errors. Error payloads use `utils.JSONError` in some routes.

4.2 Subscription Statistics

- FR-4: System computes totals: count, active count, total monthly cost, upcoming bills.

4.3 Stripe Integration (Platform Billing)

- FR-5: Create checkout session for pro plan.
- FR-6: Query pro subscription status, cancel at period end, resume.
- FR-7: Handle Stripe webhooks to keep `users.pro_plan` in sync.
- FR-8: Public pricing endpoint and payment intent for one-time payments.

Endpoints:

- POST `/api/v1/stripe/create-checkout-session` (auth)
- POST `/api/v1/stripe/create-payment-intent` (auth)
- GET `/api/v1/stripe/subscription-status` (auth)
- POST `/api/v1/stripe/cancel-subscription` (auth)
- POST `/api/v1/stripe/resume-subscription` (auth)
- GET `/api/v1/stripe/pricing` (public)
- POST `/api/v1/stripe/webhook` (public, signed)

Business rules:

- Pro access remains until period end when cancelled (grace period).
- Webhooks are source of truth; handlers update `users.pro_plan`.

---

### 5. Non-Functional Requirements

- **Performance**: Typical CRUD under 200ms p50; Stripe calls excluded.
- **Reliability**: Webhook verification; idempotent customer/session handling; logging on failures.
- **Security**: JWT auth; restrict data by `userEmail`; verify Stripe signatures; secure env vars.
- **Observability**: Structured logging in `logging`; include key fields.
- **Maintainability**: Clear separation `api`/`services`/`db`/`models`.

---

### 6. Data Requirements

Data models (from `models/subscription.go`):

- `PersonalSubscription { id, user_email, subscription_name, provider, monthly_cost, billing_cycle, next_billing_date?, status, description, created_at, updated_at }`
- `SubscriptionStats { total_subscriptions, active_subscriptions, total_monthly_cost, upcoming_bills[] }`

Lifecycle:

- Create → default `billing_cycle=monthly`, `status=active` → Update fields → Delete.

Validation helpers:

- `ValidateBillingCycle`, `ValidateSubscriptionStatus`, provider list (advisory).

---

### 7. Use Cases

- UC-1 Add subscription
- UC-2 Update cost/cycle
- UC-3 View list and details
- UC-4 Delete subscription
- UC-5 View stats
- UC-6 Upgrade to Pro (Stripe), Cancel/Resume

---

### 8. Architecture

- Gin handlers in `api/`, business logic in `services/`, persistence through `db.SubscriptionDB`, models in `models/`. Stripe integration lives in `stripe/stripe.go`. Auth via `middleware.RequireAuth()` injecting `userEmail`.

---

### 9. Error Handling and Observability

- Consistent JSON error responses in `subscriptions.go`; logging for service and Stripe operations with contextual fields.

---

### 10. Security Considerations

- Enforce authorization by `userEmail` for all personal subscription operations.
- Verify Stripe webhooks with secret and ignore API version mismatch safely.
- Do not leak other users’ data.

---

### 11. Testing and QA

- Unit tests exist for models/services; add API contract tests for all endpoints; mock Stripe for integration tests.

---

### 12. Deployment and Operations

- Environment variables configured; webhook route reachable publicly; rotate keys; monitor logs for webhook failures.

---

### 13. Risks and Mitigations

- Webhook failures → retries and alerting; ensure idempotency where possible.
- Date parsing variability → log on parse failure but proceed.

---

### 14. Acceptance Criteria

- Authenticated user can fully manage personal subscriptions.
- Stats endpoint reflects DB with correct totals.
- Stripe flows update `users.pro_plan` accurately.

---

### 15. RTM (initial)

| ID | Requirement | Type | Test |
|----|-------------|------|------|
| R-1 | CRUD personal subscriptions | FR | API tests for GET/POST/GET:id/PUT/DELETE |
| R-2 | Stats aggregation | FR | API test for `/subscriptions/stats` |
| R-3 | JWT-protected routes | NFR | Unauthorized and authorized tests |
| R-4 | Stripe webhook handling | FR | Webhook integration tests |




