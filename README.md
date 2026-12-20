# smUrl

## Table of Contents
+ [About](#about)
+ [Getting Started](#getting_started)
  + [Prerequisites](#prerequisites)
  + [Installing](#installing)
  + [Running with Docker Compose](#docker)
+ [Makefile Reference](#makefile)
+ [Usage](#usage)
  + [Endpoints](#endpoints)
  + [Example Walkthrough](#example)
+ [References](#references)
+ [Contributing](../CONTRIBUTING.md)

## About <a name = "about"></a>
smUrl is a basic URL shortening service written in Go. It lets a registered user turn a long URL into a short code, manage that short link (view, update status and expiration, or delete it), and redirect anyone who opens the short link to the original URL.

The service is built on [chi](https://github.com/go-chi/chi) for routing, [sqlx](https://github.com/jmoiron/sqlx) with PostgreSQL for storage, JWT (HS256) for authentication, and Argon2 for password hashing. Each short link has a status (`active`, `inactive`, or `expired`) and an expiration time, and links expire one year after creation by default.

This project is a learning exercise to get familiar with Go backend development. It draws on the following resources:
- [akshadjaiswal/go-backend-production](https://github.com/akshadjaiswal/go-backend-production) for the structure of a production-style Go backend.
- [GeeksforGeeks: System Design – URL Shortening Service](https://www.geeksforgeeks.org/system-design/system-design-url-shortening-service/) for the high-level design of a URL shortener.

## Getting Started <a name = "getting_started"></a>
These instructions will get you a copy of the project up and running on your local machine for development and testing purposes.

### Prerequisites <a name = "prerequisites"></a>
You need one of the following setups:

- **Docker and Docker Compose** (recommended), to run the API and PostgreSQL together.
- **Manual setup**: Go `1.27` or newer, PostgreSQL `17` (or compatible), and the `psql` client to apply migrations.
- **GNU Make**, to use the shortcut commands in the [Makefile Reference](#makefile).

```
go version
docker compose version
make --version
```

### Installing <a name = "installing"></a>

1. Clone the repository and enter the project directory:

   ```
   git clone https://github.com/vlnguyen910/smUrl.git
   cd smUrl
   ```

2. Create your local environment file and adjust the values if needed:

   ```
   cp .env.example .env
   ```

   | Variable       | Required | Default | Description                                                    |
   |----------------|----------|---------|----------------------------------------------------------------|
   | `DATABASE_URL` | Yes      | —       | PostgreSQL connection string.                                  |
   | `JWT_SERECT`   | Yes      | —       | Secret key used to sign and verify JWT tokens.                 |
   | `PORT`         | No       | `8080`  | Port the HTTP server listens on.                               |
   | `ENV`          | No       | `dev`   | Runtime environment. Controls the logger configuration.        |

   > The variable name `JWT_SERECT` is spelled this way in the code, `.env.example`, and `docker-compose.yaml`. Keep it consistent if you rename it.

3. Download the Go dependencies:

   ```
   make tidy
   ```

4. Start PostgreSQL and apply the migrations. The migrations live in `internal/migrations/` and are safe to re-run.

   With Docker Compose:

   ```
   make db-up
   make migrate
   ```

   Or with a PostgreSQL server you already run on the host (set `DATABASE_URL` if it differs from the default):

   ```
   make migrate-local
   ```

5. Start the server:

   ```
   make run
   ```

   `make run` reads the `.env` file from the project root.

### Running with Docker Compose <a name = "docker"></a>

`docker-compose.yaml` starts PostgreSQL and the API together:

```
make docker-up      # build the images and start the containers in the background
make migrate        # apply the SQL migrations (run once after the database is healthy)
```

The API is then available at `http://localhost:8080` and PostgreSQL at `localhost:5432`. Useful follow-up commands:

```
make docker-ps      # check container status
make docker-logs    # follow the API logs
make docker-down    # stop and remove the containers (the database volume is kept)
```

To also delete the database data, run `docker compose down -v`.

## Makefile Reference <a name = "makefile"></a>

Run `make help` to list all targets with their descriptions.

| Target             | Description                                                                 |
|--------------------|-----------------------------------------------------------------------------|
| `make run`         | Run the API locally with `go run` (reads `.env`).                           |
| `make build`       | Compile a static binary to `bin/smurl`.                                     |
| `make test`        | Run all tests with the race detector.                                       |
| `make cover`       | Run tests and generate `coverage.html`.                                     |
| `make fmt`         | Format all Go source files.                                                 |
| `make vet`         | Run `go vet` to catch common mistakes.                                      |
| `make tidy`        | Sync `go.mod` and `go.sum` with the source code.                            |
| `make clean`       | Remove `bin/` and coverage output.                                          |
| `make docker-up`   | Build and start the API and PostgreSQL containers in the background.        |
| `make docker-down` | Stop and remove the containers, keeping the database volume.                |
| `make docker-build`| Build the API image without starting containers.                            |
| `make docker-logs` | Follow the API container logs.                                              |
| `make docker-ps`   | Show container status.                                                      |
| `make db-up`       | Start only the PostgreSQL container and wait until it is healthy.           |
| `make db-shell`    | Open a `psql` shell inside the PostgreSQL container.                        |
| `make migrate`     | Apply all migrations inside the Compose PostgreSQL container.               |
| `make migrate-local` | Apply all migrations with the host `psql` using `DATABASE_URL`.           |

Variables you can override on the command line, for example `make migrate-local DATABASE_URL=postgres://user:pass@host:5432/db?sslmode=disable`:

| Variable       | Default                                                                 |
|----------------|-------------------------------------------------------------------------|
| `DATABASE_URL` | `postgres://smurl:smurl_dev@localhost:5432/smurl?sslmode=disable`        |
| `DB_USER`      | `smurl` (used by `make migrate` and `make db-shell`)                    |
| `DB_NAME`      | `smurl` (used by `make migrate` and `make db-shell`)                    |

## Usage <a name = "usage"></a>

Most endpoints under `/api/v1` require a JWT. Obtain a token from `/auth/login` and send it in the `Authorization` header:

```
Authorization: Bearer <token>
```

### Endpoints <a name = "endpoints"></a>

| Method | Path                    | Auth | Description                                              |
|--------|-------------------------|------|----------------------------------------------------------|
| GET    | `/health`               | No   | Health check. Returns `{"status":"ok"}`.                 |
| GET    | `/{code}`               | No   | Redirects to the original URL (`303 See Other`).         |
| POST   | `/auth/register`        | No   | Register a new user.                                     |
| POST   | `/auth/login`           | No   | Log in and receive a JWT.                                |
| GET    | `/api/v1/users`         | Yes  | List users (name, email, created date).                  |
| GET    | `/api/v1/users/{id}`    | Yes  | Get a user by ID.                                        |
| POST   | `/api/v1/url`           | Yes  | Create a short URL for the logged-in user.               |
| GET    | `/api/v1/url/{code}`    | Yes  | Get a short URL that belongs to the logged-in user.      |
| PUT    | `/api/v1/url/{code}`    | Yes  | Update the status and expiration of a short URL.         |
| DELETE | `/api/v1/url/{code}`    | Yes  | Delete a short URL.                                      |

**Register** — `POST /auth/register`

```
curl -i -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","password":"supersecret"}'
```

Name must be 2–100 characters, email must be valid, and password must be 8–72 characters. Returns `201 Created`.

**Login** — `POST /auth/login`

```
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"supersecret"}'
```

Returns `200 OK` with `{"token": "..."}`. Tokens are valid for 24 hours.

**Create a short URL** — `POST /api/v1/url`

```
curl -X POST http://localhost:8080/api/v1/url \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"originalUrl":"https://go.dev/doc/","expiresAt":"2027-12-31T00:00:00Z"}'
```

`expiresAt` is optional. If omitted, the link expires one year from now. Returns `201 Created`:

```json
{
  "shortCode": "aB3xY9z",
  "shortUrl": "http://localhost:8080/aB3xY9z",
  "status": "active",
  "expiresAt": "2027-12-31T00:00:00Z"
}
```

**Open a short URL** — `GET /{code}`

```
curl -i http://localhost:8080/aB3xY9z
```

Responds with `303 See Other` and a `Location` header pointing to the original URL. Inactive or expired links return `400 Bad Request`.

**Update a short URL** — `PUT /api/v1/url/{code}`

```
curl -i -X PUT http://localhost:8080/api/v1/url/aB3xY9z \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status":"inactive","expiresAt":"2027-12-31T00:00:00Z"}'
```

`status` must be `active`, `inactive`, or `expired`. Returns `204 No Content` on success.

**Delete a short URL** — `DELETE /api/v1/url/{code}`

```
curl -i -X DELETE http://localhost:8080/api/v1/url/aB3xY9z \
  -H "Authorization: Bearer $TOKEN"
```

Returns `204 No Content` on success.

### Example Walkthrough <a name = "example"></a>

```
# 1. Register and log in
curl -X POST http://localhost:8080/auth/register -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","password":"supersecret"}'

TOKEN=$(curl -s -X POST http://localhost:8080/auth/login -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"supersecret"}' | sed -E 's/.*"token":"([^"]+)".*/\1/')

# 2. Create a short link
curl -X POST http://localhost:8080/api/v1/url -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"originalUrl":"https://go.dev/doc/"}'

# 3. Open the short link (replace the code with the shortCode returned above)
curl -i http://localhost:8080/<shortCode>
```

## References

- [akshadjaiswal/go-backend-production](https://github.com/akshadjaiswal/go-backend-production)
- [GeeksforGeeks: System Design – URL Shortening Service](https://www.geeksforgeeks.org/system-design/system-design-url-shortening-service/)
