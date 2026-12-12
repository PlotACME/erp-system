# ACME-ERP

ACME-ERP is the ERP v1 delivery for ACME, Inc. It is a Go/Echo service with a
React and Radix UI workspace, backed by an embedded SQLite database.

## What is included

- **Authentication** — JWT sign-in (`golang-jwt/jwt`), bcrypt password hashes,
  seeded administrator account and protected API routes.
- **Product management** — product catalogue, product families, categories
  aligned with the ACME business objects (Everyday Goods, Explosives & Weapons,
  Vehicles & Gadgets), stock levels and archive status.
- **Orders API** — order creation with product snapshots and totals, status
  workflow (`pending`, `confirmed`, `fulfilled`, `cancelled`) and order history.
- **ERP UI** — the ERP Layout wireframe implemented as a header, left sidebar
  and body workspace, built with Radix UI and an orange primary colour.
- **Overview** — live counts, revenue, recent orders and low-stock products.

REST is used throughout, matching the REST constraint realized by the Products
API and Orders API. Go/Echo realizes ACME-ERP and golang-jwt/jwt realizes the
Authentication application function.

## Model mapping

| Model element | Delivery |
| --- | --- |
| WorkPackage **ERP v1** | This repository and delivery |
| ApplicationComponent **ACME-ERP** | Go/Echo service and React workspace |
| ApplicationFunction **Product Management** | Product, family and dashboard services |
| ApplicationFunction **Authentication** | JWT sign-in, bcrypt hashes and user records |
| ApplicationInterface **Products API** | `/api/products`, `/api/product-families` |
| ApplicationInterface **Orders API** | `/api/orders` |
| ApplicationInterface **ERP UI** | React/Radix UI browsing application |
| DataObject **Product**, **Product Family**, **User** | SQLite tables and Go domain models |
| Constraint **REST** | JSON over HTTP under `/api` |
| Artifact **ERP Layout** | `Header`, `Sidebar` and `Body` application shell |
| BusinessObject **Product** specializations | Product categories: Everyday Goods, Explosives & Weapons, Vehicles & Gadgets |

System software is supplied by Go/Echo, `golang-jwt/jwt` and Radix UI rather
than reimplemented.

## Requirements

- Go 1.26+
- Node.js 22+

## Run locally

```bash
npm --prefix web ci --include=dev
npm --prefix web run build
rm -rf internal/webassets/dist && cp -r web/dist internal/webassets/dist
go run ./cmd/server
```

Or use the delivery scripts:

```bash
scripts/build.sh
scripts/start.sh
```

The server listens on `PORT` (default `3000`) and can be reached at
<http://localhost:3000>. Vite development mode proxies `/api` to port 3000:

```bash
go run ./cmd/server
npm --prefix web run dev
```

## Configuration

Every setting is read from the environment, with local development defaults:

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `3000` | HTTP listen port |
| `APP_ENV` | `development` | Environment name |
| `DATABASE_PATH` | `data/acme-erp.db` | SQLite database path |
| `JWT_SECRET` | development secret | JWT signing key |
| `TOKEN_TTL_HOURS` | `24` | Session lifetime |
| `ADMIN_EMAIL` | `admin@acme.test` | Seeded administrator email |
| `ADMIN_NAME` | `ACME Administrator` | Seeded administrator name |
| `ADMIN_PASSWORD` | `acme-admin` | Seeded administrator password |

The seed account is only created when the database has no users. Set
`ADMIN_PASSWORD` and `JWT_SECRET` before the first production start.

## API

All routes except `/api/health` and `/api/auth/login` require
`Authorization: Bearer <token>`.

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/api/health` | Service health |
| `GET` | `/api/openapi.yaml` | OpenAPI 3.1 description |
| `POST` | `/api/auth/login` | Sign in and receive a JWT |
| `GET` | `/api/auth/me` | Current user |
| `GET` | `/api/users` | List users (admin only) |
| `GET` | `/api/dashboard` | Overview metrics |
| `GET` | `/api/products` | Search/filter/paginate products |
| `POST` | `/api/products` | Create a product |
| `GET` | `/api/products/:id` | Read a product |
| `PUT` | `/api/products/:id` | Update a product |
| `DELETE` | `/api/products/:id` | Delete a product |
| `GET` | `/api/product-families` | List product families |
| `POST` | `/api/product-families` | Create a product family |
| `GET` | `/api/product-families/:id` | Read a product family |
| `PUT` | `/api/product-families/:id` | Update a product family |
| `DELETE` | `/api/product-families/:id` | Delete a product family |
| `GET` | `/api/orders` | List orders |
| `POST` | `/api/orders` | Create an order |
| `GET` | `/api/orders/:id` | Read an order |
| `PATCH` | `/api/orders/:id/status` | Change an order status |

The machine-readable contract is served at `/api/openapi.yaml` and kept in
`internal/api/openapi.yaml`.

## Quality checks

```bash
scripts/check.sh
go test ./...
npm --prefix web test
```
