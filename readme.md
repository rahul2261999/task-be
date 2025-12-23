### Todo API (Go)

A small **Todo REST API** written in Go. It provides:
- **User authentication** (signup/signin) with JWT
- **Protected user profile endpoints**
- **Todo CRUD** scoped to the authenticated user

The service uses **MySQL** for persistence and Gorilla Mux for routing.

---

### Prerequisites

- **Go** \(version matching `go.mod`, e.g. Go 1.25+\)
- **MySQL** running locally (or accessible remotely)
- Ability to install Go tools (for DB migrations)

---

### Clone & install dependencies

```bash
git clone <your-repo-url>
cd todo

# Download modules
go mod download
```

---

### Configuration

Create a `.env` file in the project root (same folder as `go.mod`):

```bash
touch .env
```

Add the following variables to `.env`:

```env
# MySQL DSN used by the app
DB_DSN="root:password@(127.0.0.1:3306)/todo?parseTime=true"

# JWT secret used to sign authentication tokens
JWT_AUTHENTICATION_SECRET="change-me-to-a-strong-secret"

# Optional: application environment & port
APP_ENV=development
APP_PORT=8080
```

Update `DB_DSN` to match your local MySQL user, password, host, and database.

---

### Database migrations

This project uses **`sql-migrate`** with config at `core/db/dbconfig.yml`.

**1. Install the CLI:**

```bash
go install github.com/rubenv/sql-migrate/...@latest
```

Make sure your Go bin directory (e.g. `$GOPATH/bin`) is on your `PATH`, so the `sql-migrate` command is available.

**2. Run migrations (Up):**

```bash
sql-migrate up -config=core/db/dbconfig.yml -env=development
```

**3. Rollback (Down) – optional:**

```bash
sql-migrate down -config=core/db/dbconfig.yml -env=development
```

---

### Run the API (project setup command)

From the project root:

```bash
# Run directly
go run ./cli

# Or build a binary
go build -o bin/todo-server ./cli
./bin/todo-server
```

The server will print the environment and port, for example:

```text
Server is running in development mode on port 8080
```

---

### High‑level API overview

**Authentication (public):**
- `POST /auth/signup` – create a new user (name, email, password) and receive a JWT.
- `POST /auth/signin` – login with email/password and receive a JWT.

**Authorization:**
- All `/user` and `/todo` routes are protected by JWT.
- Send the token in the `Authorization` header:

```http
Authorization: Bearer <your-jwt-token>
```

**User routes (protected, prefix `/user`):**
- `GET /user` – get the current user profile.
- `PATCH /user` – update general user details.
- `PATCH /user/update/status` – update user status.
- `PATCH /user/update/password` – update user password.
- `DELETE /user` – delete the current user.

**Todo routes (protected, prefix `/todo`):**
- `POST /todo` – create a new todo item for the authenticated user.
- `GET /todo/list` – list todos for the current user.
- `GET /todo/{todo_id}` – get a single todo by ID.
- `PATCH /todo/{todo_id}` – update a todo.
- `DELETE /todo/{todo_id}` – delete a todo.

For more detailed request/response examples, see the docs in the `docs/` folder.

