# Running the Article Microservice

## Run Locally

### Prerequisites
- macOS with [Homebrew](https://brew.sh) installed
- Go 1.22+ (`brew install go`)
- MySQL 8.0+ (see step 1)

---

### 1. Set up MySQL

Install and start MySQL via Homebrew:

```bash
brew install mysql
brew services start mysql
```

Secure the root account (optional but recommended):

```bash
mysql_secure_installation
```

---

### 2. Create the database and run the migration

```bash
mysql -uroot -e "CREATE DATABASE IF NOT EXISTS article_db;"
mysql -uroot article_db < db/migrations/001_create_posts_table.up.sql
```

If your root account has a password:

```bash
mysql -uroot -p -e "CREATE DATABASE IF NOT EXISTS article_db;"
mysql -uroot -p article_db < db/migrations/001_create_posts_table.up.sql
```

---

### 3. Configure environment variables

Edit `.env`:

```env
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password_here
DB_NAME=article_db
SERVER_PORT=8080
```

---

### 4. Start the server

```bash
make run
```

Or directly with Go:

```bash
go run ./cmd/main.go
```

The server will be available at **http://localhost:8080**.

Test it:

```bash
curl -X POST http://localhost:8080/article/ \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Article Title Here",
    "content": "This is the article content body which must be at least two hundred characters long to pass the validation rules enforced by the server. Lorem ipsum dolor sit amet, consectetur adipiscing elit. Proin ac nibh vel velit suscipit sagittis.",
    "category": "Technology",
    "status": "Draft"
  }'
```

---

## Available Make Commands

```bash
make run      # start local server
make build    # compile binary to ./bin/server
make tidy     # go mod tidy
make migrate  # run SQL migration (requires .env)
```

---

## API Reference

Base URL (local): `http://localhost:8085`

All successful responses follow the shape:
```json
{ "status": "success", "data": { ... } }
```
All error responses:
```json
{ "status": "error", "message": "..." }
```

---

### Create Article
```
POST /article/
```
**Body:**
```json
{
  "title": "My Article Title At Least Twenty Characters",
  "content": "Content must be at least two hundred characters long. Lorem ipsum dolor sit amet, consectetur adipiscing elit. Proin ac nibh vel velit suscipit sagittis nec eget arcu. Pellentesque habitant morbi tristique senectus.",
  "category": "Technology",
  "status": "Draft"
}
```
Valid values for `status`: `Publish`, `Draft`, `Trash`

**Test:**
```bash
curl -X POST http://localhost:8085/article/ \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Article Title At Least Twenty Characters",
    "content": "Content must be at least two hundred characters long. Lorem ipsum dolor sit amet, consectetur adipiscing elit. Proin ac nibh vel velit suscipit sagittis nec eget arcu. Pellentesque habitant morbi tristique senectus.",
    "category": "Technology",
    "status": "Draft"
  }'
```

---

### List All Articles (with pagination)
```
GET /article/{limit}/{offset}
```
- `limit`: 1–100
- `offset`: 0 or more

**Test:**
```bash
curl http://localhost:8085/article/10/0
```

---

### List Published Articles
```
GET /publishedArticle/{limit}/{offset}
```
**Test:**
```bash
curl http://localhost:8085/publishedArticle/10/0
```

---

### List Draft Articles
```
GET /draftedArticle/{limit}/{offset}
```
**Test:**
```bash
curl http://localhost:8085/draftedArticle/10/0
```

---

### List Trashed Articles
```
GET /trashedArticle/{limit}/{offset}
```
**Test:**
```bash
curl http://localhost:8085/trashedArticle/10/0
```

---

### Get Article by ID
```
GET /article/{id}
```
**Test:**
```bash
curl http://localhost:8085/article/1
```

---

### Update Article (partial)
```
PATCH /article/{id}
```
All fields are optional — only provided fields will be updated.

**Body:**
```json
{
  "title": "Updated Title That Is At Least Twenty Characters",
  "status": "Publish"
}
```

**Test:**
```bash
curl -X PATCH http://localhost:8085/article/1 \
  -H "Content-Type: application/json" \
  -d '{"status": "Publish"}'
```

---

### Delete Article (permanent)
```
DELETE /article/{id}
```
**Test:**
```bash
curl -X DELETE http://localhost:8085/article/1
```

---

### Move Article to Trash
Use the Update endpoint with `status: "Trash"`:
```bash
curl -X PATCH http://localhost:8085/article/1 \
  -H "Content-Type: application/json" \
  -d '{"status": "Trash"}'
```

