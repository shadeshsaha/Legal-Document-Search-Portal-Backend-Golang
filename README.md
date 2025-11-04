# 🏛️ Legal Document Search Portal — Go Backend

This is the **backend service** for the **Legal Document Search Portal**, rebuilt using **Golang**.  
It provides a REST API endpoint to search mock legal documents by keyword and return summaries.

---

## 🚀 Features

- Built using **Go (Golang)** with the standard `net/http` package
- Supports **CORS** for frontend connectivity
- Provides a **search API** for legal documents
- Dockerized for easy deployment

---

## 📁 Project Structure

```

backend-go/
├── main.go
├── Dockerfile
├── go.mod
└── go.sum

```

---

## ⚙️ Prerequisites

Before running this backend, ensure you have:

- [Go 1.22+](https://go.dev/dl/)
- [Docker](https://www.docker.com/) (for containerized run)
- Frontend URL (React app) to connect via CORS, e.g. `http://localhost:5173`

---

## 🧩 API Endpoint

| Method | Endpoint        | Description                   |
| ------ | --------------- | ----------------------------- |
| GET    | `/api/generate` | Searches mock legal documents |

**Example Request:**

```

GET /api/generate?query=law

```

**Example Response:**

```json
[
  {
    "document": {
      "_id": "2",
      "title": "Contract Law",
      "content": "A contract must have offer, acceptance, consideration, and mutual consent to be legally binding."
    },
    "summary": "Summary: A contract must have offer, acceptance, consideration, and mutual consent to be legally binding..."
  }
]
```

**If no match found:**

```json
{ "error": "No matching legal documents found." }
```

---

## 🧠 Run Locally (Manual Setup)

```bash
# 1. Clone the repository
https://github.com/shadeshsaha/Legal-Document-Search-Portal-Backend-Golang.git
cd legal-document-search-portal/backend-go

# 2. Initialize Go module
go mod tidy

# 3. Run the server
go run main.go
```

Server will start at:
👉 `http://localhost:4000`

---

## 🐳 Run with Docker

### Step 1: Build the image

```bash
docker build -t legal-backend-go .
```

### Step 2: Run the container

```bash
docker run -p 4000:4000 legal-backend-go
```

Now your backend runs at:
👉 `http://localhost:4000`

---

## 🔗 Connect with Frontend

In your frontend (React app), update the API base URL to:

```
http://localhost:4000/api/generate
```

---

## 📚 References

- [Go net/http documentation](https://pkg.go.dev/net/http)
- [Docker official documentation](https://docs.docker.com/get-started/)
- [Go Modules Reference](https://go.dev/doc/modules)

---
