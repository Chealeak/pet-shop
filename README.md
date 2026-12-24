# Go Pet Shop

Go Pet Shop is a learning project that implements a pet-supply store REST API in Go and PostgreSQL. It explores SQL, HTTP handlers, database transactions, and reporting through four successive versions.

## Versions

The Git branches `v1`, `v2`, `v3`, and `v4` represent successive stages. Each version builds on the previous one. The sections below describe the functionality available at this stage.

## Stack

- **Go** — application language.
- **PostgreSQL** and **pgx** — database and driver.
- **chi** and **chi/render** — routing and JSON responses.
- **golang-migrate** — database migrations.
- **cleanenv** and **godotenv** — configuration.
- **testify** and **mockery** — assertions and generated product storage mocks.
- **golangci-lint** and **Task** — linting and task execution.

## Layout

```text
pet-shop/
├── cmd/
│   ├── app/          # HTTP server
│   └── migrator/     # Migration runner
├── config/           # Environment-specific YAML configuration
├── internal/
│   ├── config/       # Configuration loading
│   ├── handlers/     # HTTP handlers
│   ├── lib/          # Shared helpers
│   ├── models/       # Domain models
│   └── storage/      # Storage errors and PostgreSQL implementation
├── migrations/       # SQL migrations
├── .env.example
├── docker-compose.yml
├── Taskfile.yaml
└── go.mod
```

## Run locally

Requirements are Go 1.24 or newer, Docker with Compose, and [Task](https://taskfile.dev/) if you want to use the task commands.

1. Copy the environment template if you do not already have a `.env` file:

   ```bash
   cp .env.example .env
   ```

2. Set `POSTGRES_USER`, `POSTGRES_PASSWORD`, and `POSTGRES_DB` in `.env`. For the app running on the host, set `DATABASE_URL` to a connection string using `localhost:5432` and the same credentials. The Compose app needs the hostname `postgres` instead. Keep real credentials out of Git.

3. Start PostgreSQL and apply the migrations:

   ```bash
   docker compose up -d postgres
   task migrate
   ```

   The task runs `go run cmd/migrator/main.go --migrations-path ./migrations`. Without Task, run that command directly after setting `DATABASE_URL` in the environment or `.env`.

4. Start the server from the repository root:

   ```bash
   go run ./cmd/app
   ```

The default configuration is `config/local.yaml`. Set `APP_ENV=dev` to load `config/dev.yaml`. The local API is available at `http://localhost:8080`; use `GET /health` to check the server.

### Run with Docker Compose

With `.env` configured for Compose and `DATABASE_URL` pointing to `postgres:5432`, run:

```bash
docker compose up -d --build
```

The app container runs migrations before starting the server. Stop the services with `docker compose down`. The database volume is retained by default.

## Tests and linting

Run all Go tests from the repository root:

```bash
go test ./... -count=1
```

Product handler tests use `httptest` and a mock storage implementation, so they do not require PostgreSQL:

```bash
go test ./internal/handlers/product/ -v -count=1
```

The repository also has `tests-manual` and `tests-mockery` branches demonstrating hand-written and generated mocks. The versioned branches use the generated `Products` mock in `internal/handlers/product/mocks/Products.go`. After changing the interface, regenerate it with:

```bash
go generate ./internal/handlers/product/
```

The generation directive pins mockery to v2.53.7. Run `task linter` to invoke golangci-lint.

## v1 — Products and users

v1 provides the shop's foundation. The API manages products and users in PostgreSQL, with a health endpoint for checking that the HTTP server is running.

- Product CRUD lets clients create, list, retrieve, update, and delete products. Input validation rejects invalid IDs and negative prices or stock.
- User creation, listing, and lookup by email provide a way to identify customers.
- The initial migration creates tables for users, products, orders, order items, and transactions. The order and transaction tables prepare the schema for later stages.

### v1 endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/health` | Check server health |
| GET | `/products` | List products |
| GET | `/products/{id}` | Retrieve a product |
| POST | `/products` | Create a product |
| PUT | `/products/{id}` | Update a product |
| DELETE | `/products/{id}` | Delete a product |
| POST | `/users` | Create a user |
| GET | `/users` | List users |
| GET | `/users/{email}` | Find a user by email |

For example, create a product with a JSON body such as `{"name":"Dog food","price":12.5,"stock":20}` and a user with `{"name":"Alex","email":"alex@example.com"}`.

## v2 — Orders and order items

v2 adds the order workflow so a user can have orders with product quantities and retrieve them later.

- An order can be created for an existing user and retrieved with its items. The user's orders can also be listed by email.
- Adding an item checks product availability, decreases stock, and updates the order total. This keeps the order and inventory in sync when an item is added.

### v2 endpoints

All v1 endpoints remain available. v2 adds the following order endpoints.

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/orders` | Create an order with `user_id` and `total_price` |
| POST | `/orders/{id}/items` | Add an item with `product_id` and `quantity` |
| GET | `/orders/{id}` | Retrieve an order and its items |
| GET | `/users/{email}/orders` | List a user's orders |

## v3 — Transactional checkout

v3 adds checkout to place an entire order in one request. The earlier order and item endpoints remain available.

- `POST /checkout` accepts a user email and a nonempty list of items.
- The PostgreSQL transaction locks product rows, checks stock, deducts quantities, calculates the total from stored prices, and writes the order, items, and a transaction record with status `completed`.
- If a step fails, the transaction is rolled back. This prevents a partially saved checkout or a stock deduction without the corresponding order.

### v3 endpoint

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/checkout` | Place an order atomically |

Example request body

```json
{
  "email": "alex@example.com",
  "items": [
    {"product_id": 1, "quantity": 2}
  ]
}
```

A successful checkout returns the new `order_id`. An unknown user, unknown product, or insufficient stock produces an error response. The transaction record is stored locally in the database; no external payment gateway is integrated.

## v4 — Order history and popular products

v4 adds read endpoints for reviewing purchases and identifying popular products.

- Order history returns a user's orders with item details, including product names, product prices, and transaction status. Orders without a transaction are shown with status `unpaid`.
- Popular products ranks up to five products by the total quantity in orders with completed transactions. Ties are sorted by product ID. The response includes `total_sold` for each product.

### v4 endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/users/{email}/history` | Retrieve detailed order history and transaction status |
| GET | `/products/popular` | Retrieve the five most popular products by quantity sold |

All v2 order routes and the v3 checkout route remain available.
