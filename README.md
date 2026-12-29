# Go Pet Shop

Go Pet Shop is a REST API for managing a pet-supply store. It provides a product catalog, customer management, order processing, checkout, and purchase reporting. The service is written in Go and stores data in PostgreSQL.

## Service capabilities

- Manage products, prices, and available stock.
- Create customers and look them up by email.
- Create orders, add items, and retrieve order details.
- Place an order in a database transaction that checks stock, calculates the total from stored product prices, and records the transaction.
- Retrieve a customer's order history and the five most popular products by quantity sold.
- Check service availability through the health endpoint.

## Version history

Each version includes the functionality of the preceding versions.

### v1 — Product catalog and customers

Added the product catalog, customer management, and health endpoint. Product operations maintain names, prices, and stock; customer lookup by email identifies the buyer. PostgreSQL migrations create the service tables, and the HTTP health endpoint provides a simple availability check.

### v2 — Orders and order items

Added order creation, item management, order details, and lookup of a customer's orders. These endpoints let clients build an order incrementally. Adding an item checks availability, deducts stock, and updates the total using the stored product price. New orders start at zero.

### v3 — Transactional checkout

Added `POST /checkout` to place a complete order in one request. The database transaction locks product rows, checks and deducts stock, calculates the total, and saves the order, items, and transaction record together. Rolling back on failure prevents partial checkout.

### v4 — Purchase reporting

Added customer order history and the popular products endpoint. History includes item details and transaction status for reviewing purchases. The popularity report ranks up to five products by quantity in completed transactions, helping identify best sellers.

## Technology

- **Go** — HTTP service and application logic
- **PostgreSQL** and **pgx** — data storage and database access
- **chi** and **chi/render** — HTTP routing and JSON responses
- **golang-migrate** — database schema migrations
- **cleanenv** and **godotenv** — configuration
- **testify** and **mockery** — tests and generated mocks
- **golangci-lint** and **Task** — linting and development commands

## API

| Method | Path | Description |
| --- | --- | --- |
| GET | `/health` | Check service health |
| GET | `/products` | List products |
| GET | `/products/{id}` | Retrieve a product |
| POST | `/products` | Create a product |
| PUT | `/products/{id}` | Update a product |
| DELETE | `/products/{id}` | Delete a product |
| GET | `/products/popular` | List the five most popular products |
| POST | `/users` | Create a customer |
| GET | `/users` | List customers |
| GET | `/users/{email}` | Retrieve a customer by email |
| POST | `/orders` | Create an order |
| POST | `/orders/{id}/items` | Add an item to an order |
| GET | `/orders/{id}` | Retrieve an order and its items |
| GET | `/users/{email}/orders` | List a customer's orders |
| POST | `/checkout` | Place an order atomically |
| GET | `/users/{email}/history` | Retrieve order history with item and transaction details |

### Request examples

Create a product with `POST /products`

```json
{"name":"Dog food","price":12.5,"stock":20}
```

Create a customer with `POST /users`

```json
{"name":"Alex","email":"alex@example.com"}
```

Create an empty order with `POST /orders`

```json
{"user_id":1}
```

The order starts with a total of zero. Adding an item through `POST /orders/{id}/items` updates stock and the order total using the product price in the database.

```json
{"product_id":1,"quantity":2}
```

Alternatively, place a complete order with `POST /checkout`

```json
{
  "email": "alex@example.com",
  "items": [{"product_id":1,"quantity":2}]
}
```

Checkout locks the relevant product rows, checks and deducts stock, and saves the order, items, and transaction record in one database transaction. A failure rolls back the changes. The service records transaction status in PostgreSQL; it does not integrate with an external payment gateway.

## Run locally

Requirements are Go 1.24 or newer and Docker with Compose. [Task](https://taskfile.dev/) is optional.

1. Copy `.env.example` to `.env` if you do not already have a configuration file.

   ```bash
   cp .env.example .env
   ```

2. Set `POSTGRES_USER`, `POSTGRES_PASSWORD`, and `POSTGRES_DB`. For the application running on the host, set `DATABASE_URL` to a connection string using `localhost:5432` and the same credentials. Keep credentials out of Git.

3. Start PostgreSQL and apply migrations.

   ```bash
   docker compose up -d postgres
   go run ./cmd/migrator --migrations-path ./migrations
   ```

   The equivalent Task command is `task migrate`.

4. Start the server.

   ```bash
   go run ./cmd/app
   ```

The default configuration is `config/local.yaml`. Set `APP_ENV=dev` to load `config/dev.yaml`. The local API is available at `http://localhost:8080`.

### Run with Docker Compose

For the Compose application, configure `DATABASE_URL` to use `postgres:5432` as the database address.

```bash
docker compose up -d --build
```

The app container runs migrations before starting the server. Stop the services with `docker compose down`. The database volume is retained by default.

## Database migrations

Migrations are stored in `migrations/` as numbered `.up.sql` and `.down.sql` pairs. With the [golang-migrate CLI](https://github.com/golang-migrate/migrate) installed, create a pair with

```bash
migrate create -ext sql -dir migrations -seq -digits 4 migration_name
```

Fill in the up migration and its reverse in the down migration. Apply pending migrations with

```bash
go run ./cmd/migrator --migrations-path ./migrations
```

## Project layout

```text
cmd/app/             HTTP server
cmd/migrator/        Migration runner
config/              Environment-specific configuration
internal/config/     Configuration loading
internal/handlers/   HTTP handlers
internal/lib/        Logging and validation helpers
internal/models/     Domain models
internal/storage/    Storage errors and PostgreSQL implementation
migrations/          SQL migrations
```

## Tests and linting

Run tests and linting from the repository root

```bash
go test ./... -count=1
task linter
```

Product handler tests use `httptest` and mocked storage and do not require PostgreSQL. After changing the `Products` interface, regenerate its mock with

```bash
go generate ./internal/handlers/product/
```
