### Todo API – Detailed Endpoints

This document provides more detailed information about the main HTTP endpoints exposed by the Todo API.

---

### Authentication

#### `POST /auth/signup`

- **Description**: Register a new user and receive an authentication token.
- **Body (JSON)**:

```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "my-strong-password"
}
```

- **Response (201)**:

```json
{
  "message": "User signed up successfully",
  "data": {
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "status": "pending",
      "type": "regular"
    },
    "token": "<jwt-token>"
  }
}
```

---

#### `POST /auth/signin`

- **Description**: Login with email and password and receive an authentication token.
- **Body (JSON)**:

```json
{
  "email": "john@example.com",
  "password": "my-strong-password"
}
```

- **Response (200)**:

```json
{
  "message": "User logged in successfully",
  "data": {
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "status": "active",
      "type": "regular"
    },
    "token": "<jwt-token>"
  }
}
```

Use the returned `token` in the `Authorization` header for all protected routes:

```http
Authorization: Bearer <jwt-token>
```

---

### User

All `/user` endpoints require a valid JWT.

#### `GET /user`

- **Description**: Get the profile of the currently authenticated user.
- **Headers**:
  - `Authorization: Bearer <jwt-token>`

---

#### `PATCH /user`

- **Description**: Update basic user information (e.g. name).
- **Headers**:
  - `Authorization: Bearer <jwt-token>`
- **Body (example)**:

```json
{
  "name": "New Name"
}
```

---

#### `PATCH /user/update/status`

- **Description**: Update the user status (e.g. from `pending` to `active`).
- **Headers**:
  - `Authorization: Bearer <jwt-token>`

---

#### `PATCH /user/update/password`

- **Description**: Update the user password.
- **Headers**:
  - `Authorization: Bearer <jwt-token>`
- **Body (example)**:

```json
{
  "old_password": "old-password",
  "new_password": "new-strong-password"
}
```

---

#### `DELETE /user`

- **Description**: Delete the currently authenticated user.
- **Headers**:
  - `Authorization: Bearer <jwt-token>`

---

### Todos

All `/todo` endpoints require a valid JWT.

#### `POST /todo`

- **Description**: Create a new todo for the authenticated user.
- **Headers**:
  - `Authorization: Bearer <jwt-token>`
- **Body (example)**:

```json
{
  "title": "Buy groceries",
  "description": "Milk, eggs, bread",
  "due_date": "2025-12-31T23:59:59Z"
}
```

---

#### `GET /todo/list`

- **Description**: List all todos for the authenticated user.
- **Headers**:
  - `Authorization: Bearer <jwt-token>`

---

#### `GET /todo/{todo_id}`

- **Description**: Get a single todo by its ID.
- **Headers**:
  - `Authorization: Bearer <jwt-token>`

---

#### `PATCH /todo/{todo_id}`

- **Description**: Update fields of an existing todo.
- **Headers**:
  - `Authorization: Bearer <jwt-token>`
- **Body (example)**:

```json
{
  "title": "Buy groceries and snacks",
  "completed": true
}
```

---

#### `DELETE /todo/{todo_id}`

- **Description**: Delete a todo by its ID.
- **Headers**:
  - `Authorization: Bearer <jwt-token>`


