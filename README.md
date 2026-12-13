# ACME-ERP

ERP v1 for ACME, Inc. A single delivery: a Go/Echo backend exposing the
Products API, the Orders API and Authentication over REST, and an ERP UI
built with Radix UI.

## Stack

- **Backend** — Go 1.27 with [Echo](https://echo.labstack.com) and
  [golang-jwt/jwt](https://github.com/golang-jwt/jwt).
- **Frontend** — React 19, TypeScript and [Radix UI](https://www.radix-ui.com),
  built with Vite and served by the backend.

## Data

The model names no database, so data is held in memory and seeded with the
three product categories the model defines: Everyday Goods, Explosives &
Weapons, and Vehicles & Gadgets.

## Run

```sh
# install
go mod download && npm --prefix web ci

# build
npm --prefix web run build && go build -o bin/acme-erp .

# start (reads PORT, WEB_DIST and JWT_SECRET from the environment)
scripts/start.sh
```

The server listens on `0.0.0.0:3000` by default and serves both the REST APIs
under `/api` and the ERP UI at `/`.

### Demo account

Sign in as `manager` / `acme123` (role: Product Manager), or register a new
account from the login screen.

## Interfaces

- `POST /api/auth/register`, `POST /api/auth/login`, `GET /api/auth/me`
- `GET|POST /api/products`, `GET|PUT|DELETE /api/products/:id`
- `GET|POST /api/product-categories`, `PUT|DELETE /api/product-categories/:id`
- `GET|POST /api/orders`, `GET /api/orders/:id`, `PATCH /api/orders/:id/status`

### Orders API

Orders are captured with customer details, a shipping address and product
lines. Prices and totals are computed from the product catalog at capture
time. Products are addressed by their website slug (for example
`acme-tote-01`), so the same catalog identifiers used by the ACME website can
be submitted.

```json
POST /api/orders
{
  "customer": { "name": "Ada Lovelace", "email": "ada@example.com" },
  "shipping": {
    "address": "1 ACME Way",
    "city": "Springfield",
    "postal_code": "12345",
    "country": "United States"
  },
  "items": [{ "product_id": "acme-tote-01", "quantity": 2 }]
}
```

`GET /api/orders` accepts an optional `customerEmail` query parameter and
returns `{ "orders": [...], "total": n }`. `GET /api/orders/:id` returns a
single order. `PATCH /api/orders/:id/status` accepts `processing`,
`confirmed`, `fulfilled` or `cancelled`.

All Orders API routes require `Authorization: Bearer <token>` from
`POST /api/auth/login`.
