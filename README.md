# Chirpy API 🐦

A simple Twitter-like REST API built with **Go**, **PostgreSQL**, **SQLC**, and **Goose**.  
This project was built as part of a backend learning course, covering essential backend development concepts such as authentication, database migrations, and query handling.

---

## 🚀 Features

- **User Authentication**
  - Register and log in users with secure password hashing.
  - Token-based authentication for protected endpoints.

- **Chirps (Posts)**
  - Create, read, and retrieve chirps.
  - Filter chirps by author using query parameters.
  - Sort chirps by creation date (ascending or descending).
  
- **Data Persistence**
  - PostgreSQL database with migrations managed by Goose.
  - SQLC for type-safe database queries.

---

## 🧱 Tech Stack

- **Language:** Go 1.22+
- **Database:** PostgreSQL
- **Migrations:** Goose
- **Query Builder:** SQLC
- **Authentication:** Bearer token system
- **API Format:** JSON REST API

---

## ⚙️ Setup Instructions

### 1. Clone the Repository

```bash
git clone https://github.com/AndiRidhoMB/chirpy.git
cd chirpy
```

### 2. Set Up PostgreSQL

Create a PostgreSQL database:
```bash
createdb chirpy
```

Update your connection string in `.env` or in your code (depending on how you configured it):
```
DATABASE_URL=postgres://user:password@localhost:5432/chirpy?sslmode=disable
```

### 3. Run Migrations

Use Goose to apply the migrations:
```bash
goose up
```

### 4. Generate SQLC Code

```bash
sqlc generate
```

### 5. Run the Server

```bash
go run .
```

Server should start on:
```
http://localhost:8080
```

---

## 🧩 API Endpoints

### Authentication
| Method | Endpoint | Description |
|--------|-----------|-------------|
| `POST` | `/api/users`   | Register a new user |
| `PUT`  | `/api/users`   | update user's email and password |
| `POST` | `/api/login`   | Log in and receive access & refresh tokens |
| `POST` | `/api/refresh` | Refresh access token |
| `POST` | `/api/revoke`  | Revoke a refresh token |


### Chirps
| Method   | Endpoint | Description |
|----------|----------|-------------|
| `POST`   | `/api/chirps` | Create a new chirp |
| `GET`    | `/api/chirps` | Get all chirps |
| `GET`    | `/api/chirps?author_id={uuid}` | Get chirps by author |
| `GET`    | `/api/chirps?sort=asc/desc` | Sort chirps by creation date |
| `GET`    | `/api/chirps/{chirpID}` | Get a single chirp by ID |
| `DELETE` | `/api/chirps/{chirpID}` | Delete a chirp (only if user is author) |


---

## 🧠 Lessons Learned

- Building REST APIs in Go
- Managing database schemas with migrations
- Using SQLC for safe query generation
- Handling optional query parameters
- Implementing token authentication
- Sorting and filtering in-memory data
- Writing clean, structured Go code

---