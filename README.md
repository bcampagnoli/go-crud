<div align="center">

# 👤 Go CRUD

**A user API built in Go.**<br>
Routing with chi, hand-written validation and a thread-safe in-memory store.

![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)
![chi](https://img.shields.io/badge/router-chi_v5-6E4AFF)
![Storage](https://img.shields.io/badge/storage-in--memory-lightgrey)

</div>

---

## 📖 Table of contents

- [About](#-about)
- [Features](#-features)
- [How it works](#-how-it-works)
- [Technical highlights](#-technical-highlights)
- [Tech stack](#️-tech-stack)
- [Getting started](#-getting-started)
- [API reference](#-api-reference)
- [Tests](#-tests)
- [Project structure](#-project-structure)

---

## 💡 About

Go CRUD is a small REST API to manage users. It was built to practice the basics of a Go web service:

- how to organize **routes and handlers** with chi on top of `net/http`;
- how to **validate input** and return clear errors;
- how to keep the **storage behind an interface**, separate from the HTTP code.

> This is a study project. It has no authentication, and the data is lost when the server stops.

## ✨ Features

| | |
|---|---|
| 👥 **Users** | Create, list, find, update and delete users. |
| ✏️ **Partial updates** | Send only the fields you want to change. |
| ✅ **Validation** | Size limits for each field, with one error message per field. |
| 💾 **In-memory storage** | There is no database to install. |

## 🔄 How it works

```mermaid
sequenceDiagram
    autonumber
    actor C as Client
    participant R as chi router
    participant H as Handler
    participant V as Validator
    participant S as UserRepo

    C->>R: PUT /api/users/{id}
    R->>H: updateUser
    H->>H: Checks the UUID (or 400)
    H->>H: Decodes the JSON body (or 422)
    H->>V: Checks the fields that were sent
    V-->>H: Errors by field (or 400)
    H->>S: Update(id, user)
    S-->>H: Updated user (or 404)
    H-->>C: 200 with the user
```

## 🧠 Technical highlights

- **Storage behind an interface.** The handlers depend on `userRepo`, so the in-memory store can be replaced by a database without changing them. → [`routes.go`](cmd/routes.go)
- **Safe for concurrent requests.** Go serves each request in its own goroutine, so a `sync.RWMutex` protects the map. → [`store.go`](internal/store/store.go)
- **Small validator.** It collects the first error of each field, and sizes are counted in characters, not bytes, so accents count as one. → [`validator.go`](internal/validator/validator.go)
- **Limits on the server.** Request bodies are capped at 1 MiB and the server has read and write timeouts. → [`main.go`](cmd/main.go)

## 🛠️ Tech stack

| Layer | Tools |
|---|---|
| **Language** | Go 1.23+ |
| **Server** | `net/http`, [chi](https://github.com/go-chi/chi) |
| **Storage** | Map in memory |
| **IDs** | [google/uuid](https://github.com/google/uuid) |
| **Tests** | `testing`, `httptest` |

## 🚀 Getting started

**Requirements:** [Go](https://go.dev/dl/) 1.23+.

```bash
git clone https://github.com/bcampagnoli/go-crud.git
cd go-crud

go run ./cmd
```

The API runs at **http://localhost:3000**.

## 📡 API reference

| Method | Route | Description | Success |
|---|---|---|---|
| `GET` | `/` | Health check | `200` |
| `GET` | `/api/users` | Lists all users, sorted by name | `200` |
| `GET` | `/api/users/{id}` | Finds a user | `200` |
| `POST` | `/api/users` | Creates a user | `201` |
| `PUT` | `/api/users/{id}` | Updates the fields that were sent; blank fields are ignored | `200` |
| `DELETE` | `/api/users/{id}` | Deletes a user and returns it | `200` |

**Fields** (all required on `POST`; spaces at the start and end are removed)

| Field | Size |
|---|---|
| `first_name` | 2 to 20 characters |
| `last_name` | 2 to 20 characters |
| `bio` | 20 to 450 characters |

**Response with one user** (the list comes as `{ "users": [...] }`)

```json
{
  "user": {
    "first_name": "Ana",
    "last_name": "Silva",
    "bio": "Backend developer who likes Go.",
    "id": "a656eaa6-0ba5-4870-82a9-bf8e4d914811"
  }
}
```

**Errors**

| Status | When |
|---|---|
| `400` | The ID is not a UUID, or a field is invalid. Invalid fields come as `{ "field": "message" }`. |
| `404` | No user has the given ID. |
| `413` | The body is larger than 1 MiB. |
| `422` | The body is not valid JSON. |

**Examples** (replace `<id>` with a user ID; use Git Bash on Windows)

```bash
# Create
curl -X POST http://localhost:3000/api/users \
  -d '{"first_name":"Ana","last_name":"Silva","bio":"Backend developer who likes Go."}'

# List
curl http://localhost:3000/api/users

# Find
curl http://localhost:3000/api/users/<id>

# Update (one or more fields)
curl -X PUT http://localhost:3000/api/users/<id> \
  -d '{"last_name":"Souza"}'

# Delete
curl -X DELETE http://localhost:3000/api/users/<id>
```

## ✅ Tests

```bash
go test ./...
```

The tests cover the full life of a user over HTTP, the validation and error responses, and concurrent access to the store. Add `-race` to turn on Go's race detector (it needs cgo and a C compiler).

## 📁 Project structure

```
cmd/
├── main.go              # Starts the HTTP server
├── routes.go            # Routes and handlers
└── routes_test.go       # API tests
internal/
├── store/
│   ├── store.go         # In-memory user storage
│   └── store_test.go    # Order and concurrency tests
└── validator/
    └── validator.go     # Validation helpers
```

<div align="center">
<sub>Made by <a href="https://github.com/bcampagnoli">@bcampagnoli</a></sub>
</div>
