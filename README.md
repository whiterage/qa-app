# QA API Service

API-сервис для управления вопросами и ответами, реализованный на Go с использованием PostgreSQL, GORM и Docker.

## Технологии

- **Go 1.21** - основной язык программирования
- **PostgreSQL** - база данных
- **GORM** - ORM для работы с БД
- **Goose** - миграции базы данных
- **Gorilla Mux** - HTTP роутер
- **Docker & Docker Compose** - контейнеризация

## Архитектура проекта

```
qa-api/
├── cmd/
│   └── server/
│       └── main.go          # Точка входа приложения
├── internal/
│   ├── models/              # Модели данных
│   ├── repository/          # Слой работы с БД
│   ├── service/             # Бизнес-логика
│   └── handler/             # HTTP обработчики
├── migrations/              # Миграции базы данных
├── Dockerfile
├── docker-compose.yml
└── README.md
```

## API Endpoints

### Questions (Вопросы)

- `GET /questions/` - Получить список всех вопросов
- `POST /questions/` - Создать новый вопрос
  ```json
  {
    "text": "Текст вопроса"
  }
  ```
- `GET /questions/{id}` - Получить вопрос и все ответы на него
- `DELETE /questions/{id}` - Удалить вопрос (каскадно удаляет все ответы)

### Answers (Ответы)

- `POST /questions/{id}/answers/` - Добавить ответ к вопросу
  ```json
  {
    "user_id": "uuid-пользователя",
    "text": "Текст ответа"
  }
  ```
- `GET /answers/{id}` - Получить конкретный ответ
- `DELETE /answers/{id}` - Удалить ответ

## Запуск проекта

### Требования

- Docker
- Docker Compose

### Быстрый старт

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd qa-api
```

2. Запустите проект через Docker Compose:
```bash
docker-compose up --build
```

Приложение будет доступно по адресу: `http://localhost:8080`

База данных PostgreSQL будет доступна на порту `5432`.

### Остановка

```bash
docker-compose down
```

Для полной очистки (включая данные БД):
```bash
docker-compose down -v
```

## Примеры использования

### Создать вопрос

```bash
curl -X POST http://localhost:8080/questions/ \
  -H "Content-Type: application/json" \
  -d '{"text": "Что такое Go?"}'
```

### Получить все вопросы

```bash
curl http://localhost:8080/questions/
```

### Получить вопрос с ответами

```bash
curl http://localhost:8080/questions/1
```

### Добавить ответ

```bash
curl -X POST http://localhost:8080/questions/1/answers/ \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user-123", "text": "Go - это язык программирования"}'
```

### Удалить вопрос

```bash
curl -X DELETE http://localhost:8080/questions/1
```

## Тестирование

Запуск тестов:
```bash
go test ./...
```

Или для конкретного пакета:
```bash
go test ./internal/handler
```

## Особенности реализации

- ✅ Чистая архитектура с разделением на слои (handler, service, repository)
- ✅ Каскадное удаление ответов при удалении вопроса
- ✅ Валидация входных данных
- ✅ Логирование всех HTTP запросов
- ✅ Миграции базы данных через Goose
- ✅ Полная контейнеризация через Docker
- ✅ Unit-тесты для handlers

## Структура базы данных

### Таблица `questions`
- `id` (SERIAL PRIMARY KEY)
- `text` (TEXT NOT NULL)
- `created_at` (TIMESTAMP)

### Таблица `answers`
- `id` (SERIAL PRIMARY KEY)
- `question_id` (INTEGER, FOREIGN KEY -> questions.id ON DELETE CASCADE)
- `user_id` (VARCHAR(255) NOT NULL)
- `text` (TEXT NOT NULL)
- `created_at` (TIMESTAMP)

## Переменные окружения

- `DATABASE_URL` - строка подключения к PostgreSQL (по умолчанию используется значение из docker-compose)
- `PORT` - порт для HTTP сервера (по умолчанию 8080)

