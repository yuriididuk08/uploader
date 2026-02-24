# Uploader Demo

This is a simple **Go-based file uploader microservice** with user authentication and PostgreSQL logging.
It demonstrates core **Go concepts, HTTP handling, PostgreSQL integration, and basic microservice patterns**.

---

## Features

* User registration and login (username/password, no JWT)
* File upload (limit **200 KB**) and delete
* Operations logged in **PostgreSQL**
* Logs printed to **stdout** for easy container debugging
* Two services (optional):

  * `auth-service` – user management
  * `storage-service` – file handling
* Demonstrates **Go net/http**, basic **OOP patterns**, **repository pattern**, and **service separation**

---

## Requirements

* Docker & Docker Compose
* Go 1.24+ (for local development)
* PostgreSQL (via Docker Compose)

---

## Setup

Clone the repository:

```bash
git clone <repo_url>
cd uploader-demo
```

Start services with Docker Compose:

```bash
docker-compose up --build
```

This will start:

* `auth-service` → port **8001**
* `storage-service` → port **8002**
* `postgres` → port **5432** (internal)

The DB is initialized from `init.sql`.

---

## Endpoints

### Auth Service

* **Register**

```http
POST /register
Content-Type: application/json

{
  "user": "username",
  "pass": "password"
}
```

* **Login**

```http
POST /login
Content-Type: application/json

{
  "user": "username",
  "pass": "password"
}
```

---

### Storage Service

* **Upload File** (≤200 KB)

```http
POST /upload
Form fields:
- user: username
- pass: password
- file: file to upload
```

* **Delete File**

```http
POST /delete
Form fields:
- user: username
- pass: password
- file: filename to delete
```

---

## Testing Examples

**1. Register user**

```bash
curl -X POST http://localhost:8001/register \
     -d '{"user":"test1","pass":"12345"}' \
     -H "Content-Type: application/json"
```

**2. Login user**

```bash
curl -X POST http://localhost:8001/login \
     -d '{"user":"test1","pass":"12345"}' \
     -H "Content-Type: application/json"
```

**3. Upload small file**

```bash
echo "Hello World!" > small.txt
curl -X POST http://localhost:8002/upload \
     -F "user=test1" \
     -F "pass=12345" \
     -F "file=@small.txt"
```

**4. Upload file exceeding 200 KB**

```bash
head -c 300000 /dev/urandom > big.txt
curl -X POST http://localhost:8002/upload \
     -F "user=test1" \
     -F "pass=12345" \
     -F "file=@big.txt"
```

**5. Delete file**

```bash
curl -X POST http://localhost:8002/delete \
     -F "user=test1" \
     -F "pass=12345" \
     -F "file=small.txt"
```

**6. View logs in container**

```bash
docker logs uploader-demo-storage-1
```

---

## Project Structure

```
project/
├── auth-service/
│   ├── main.go
│   ├── handler.go
│   ├── service.go
│   ├── repository.go
│   └── model.go
├── storage-service/
│   ├── main.go
│   ├── handler.go
│   ├── service.go
│   ├── repository.go
│   ├── middleware.go
│   └── storage.go
├── docker-compose.yml
└── init.sql
```

---

## Notes

* File storage directory: `./data` inside `storage-service` container
* Operations like upload/delete are **logged to PostgreSQL and stdout**
* Max file size enforced on server-side using `http.MaxBytesReader` and `io.LimitedReader`
