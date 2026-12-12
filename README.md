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
- `GET /api/orders` — the model defines no order data object for ERP v1, so
  this returns an empty result set.
