# Habit Tracker

Локальный трекер привычек на Go со статическим интерфейсом, JSON-хранилищем и микросервисным разделением.

## Сервисы

- **Habits Service** (`localhost:8080`) - UI, CRUD привычек, отметки, JSON-хранилище.
- **Analytics Service** (`localhost:8081`) - сводка дня, фокус, общий процент выполнения, самая длинная серия.

Пользователь открывает только `http://localhost:8080`. Habits Service проксирует `/api/summary` в Analytics Service.

## Запуск

В первом терминале:

```powershell
go run ./cmd/analytics-service
```

Во втором терминале:

```powershell
go run .
```

После старта откройте:

```text
http://localhost:8080
```

## Сборка exe

```powershell
go build -o bin\analytics-service.exe .\cmd\analytics-service
go build -o bin\habits-service.exe .
```

Запуск собранных сервисов:

```powershell
.\bin\analytics-service.exe
.\bin\habits-service.exe
```

## Переменные окружения

- `PORT` - порт конкретного запускаемого сервиса.
- `HABIT_DATA_PATH` - путь к JSON-файлу данных для Habits Service.
- `ANALYTICS_URL` - адрес Analytics Service для Habits Service, по умолчанию `http://localhost:8081`.
- `HABITS_URL` - адрес Habits Service для Analytics Service, по умолчанию `http://localhost:8080`.

## Возможности

- привычки с категорией, цветом, заметкой и недельной целью;
- ежедневные отметки, настроение и короткие заметки к дню;
- текущая и лучшая серия;
- прогресс недели и процент выполнения;
- 30-дневная тепловая карта;
- поиск и фильтр по статусу дня;
- подтверждение перед полным удалением привычки;
- REST API: `/api/habits`, `/api/summary`, `/api/habits/{id}/checkins`.

## Документация

- [Инструкция пользователя](docs/USER_GUIDE.md)

Данные сохраняются в `data/habits.json`. Для одиночного desktop/exe сценария JSON-файл остается простым и переносимым вариантом хранения.
