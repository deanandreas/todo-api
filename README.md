# Todo API

A high-performance, secure REST API written in Go, powered by PostgreSQL, and featuring a built-in interactive developer documentation interface designed with HTMX and Tailwind CSS.

---

## 🚀 Features

* **JWT-Based Authentication**: Secure registration and login endpoints.
* **RESTful Todo Management**: Full CRUD operations for task management.
* **Database Pooling**: Utilizing `jackc/pgx/v5` for optimized PostgreSQL connection handling.
* **Interactive Docs**: Beautiful, built-in developer documentation with a "one-click" response copier, eliminating the need for external tools like Swagger or Postman.
* **Clean Architecture**: Decoupled routes, servers, and database layer.

---

## 🛠️ Tech Stack

* **Language:** Go (Golang)
* **Database:** PostgreSQL
* **Frontend Components (Docs):** HTMX, Tailwind CSS (embedded using Go's standard `embed` library)

---

## ⚙️ Environment Variables

Create a `.env` file in your root directory based on the following configurations:

```env
PORT=8080
DATABASE_URL=postgres://your_username:your_password@localhost:5432/todo_db?sslmode=disable
JWT_SECRET=your_super_secret_key_here
