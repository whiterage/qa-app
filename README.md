# QA API Service

A Q&A API in Go, backed by PostgreSQL, GORM, and Goose migrations, fully containerized.

## Stack

- Go 1.23
- PostgreSQL
- GORM
- Goose, for migrations
- Gorilla Mux
- Docker & Docker Compose

## Project layout

```
cmd/server/           entry point
internal/
  models/              data models
  repository/          database access
  service/              business logic
  handler/              HTTP handlers, request logging
migrations/            Goose SQL migrations
```

## API

### Questions

- `GET /questions/` — list all questions
- `POST /questions/` — create a question: `{ "text": "..." }`
- `GET /questions/{id}` — get a question with all of its answers
- `DELETE /questions/{id}` — delete a question (cascades to its answers)

### Answers

- `POST /questions/{id}/answers/` — add an answer: `{ "user_id": "...", "text": "..." }`
- `GET /answers/{id}` — get one answer
- `DELETE /answers/{id}` — delete an answer

## Running it

```bash
git clone https://github.com/whiterage/qa-api-service.git
cd qa-api-service
docker-compose up --build
```

The API is available on `http://localhost:8080`, PostgreSQL on `5432`. Goose applies migrations
automatically before the server starts.

```bash
docker-compose down       # stop
docker-compose down -v    # stop and drop the database volume
```

## Examples

```bash
curl -X POST http://localhost:8080/questions/ \
  -H "Content-Type: application/json" \
  -d '{"text": "What is Go?"}'

curl http://localhost:8080/questions/

curl http://localhost:8080/questions/1

curl -X POST http://localhost:8080/questions/1/answers/ \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user-123", "text": "Go is a programming language"}'

curl -X DELETE http://localhost:8080/questions/1
```

## Tests

```bash
go test ./...
go test ./internal/handler   # a single package
```

## Schema

**`questions`** — `id` (serial PK), `text`, `created_at`

**`answers`** — `id` (serial PK), `question_id` (FK → `questions.id`, `ON DELETE CASCADE`),
`user_id`, `text`, `created_at`

## Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `DATABASE_URL` | value from `docker-compose.yml` | PostgreSQL connection string |
| `PORT` | `8080` | HTTP listen port |
