# inVision U — Платформа отбора кандидатов на основе SJT

Платформа ситуационных тестов (SJT) для отбора кандидатов в inVision U. Кандидаты отвечают на 100 вопросов с ранжированием вариантов по 10 лидерским компетенциям, затем пишут 5 эссе на критическое мышление. Claude AI оценивает оба компонента, выявляет тревожные сигналы и формирует рекомендации к собеседованию. Механизм Distance Traveled корректирует баллы с учётом образовательного бэкграунда для компенсации системного неравенства.

## Архитектура

```
invisionu-sjt/
├── api/        Go 1.25 REST API (chi, PostgreSQL, Redis, Claude AI)
├── bot/        Go Telegram-бот (SJT + эссе через чат)
├── web/        Next.js 14 фронтенд (сценарий кандидата + панель комиссии)
└── docker-compose.yml
```

**Инфраструктура:** PostgreSQL 16 (данные) · Redis 7 (сессии, очередь задач, состояние бота)

**Конвейер оценивания:**
1. Кандидат проходит SJT (100 вопросов) + эссе (5 открытых вопросов) → сохраняется в PostgreSQL
2. `POST /api/v1/attempts/:id/complete` ставит задачу в очередь Redis Stream
3. Воркер выполняет три прохода Claude: оценка по компетенциям → генерация инсайтов → оценка эссе
4. Механизм Distance Traveled применяет корректировку на основе бэкграунда кандидата
5. Панель комиссии отображает исходные + скорректированные баллы, оценки эссе и тревожные сигналы

**Роли:** `candidate` · `committee` · `admin`
**Авторизация:** JWT (access token 24 ч + refresh token 30 д)

---

## Требования

| Инструмент | Версия |
|---|---|
| Docker + Docker Compose | 24+ |
| Go | 1.25+ (только для локальной разработки) |
| Node.js | 20+ (только для локальной разработки) |

---

## Быстрый старт (Docker)

```bash
# 1. Клонирование
git clone https://github.com/yabanci/invisionu-sjt.git
cd invisionu-sjt

# 2. Создание файла окружения
cp .env.example .env
# Отредактируйте .env — как минимум задайте AI_API_KEY и JWT_SECRET

# 3. Запуск (API + web + postgres + redis)
docker compose up -d --build

# 4. Заполнение базы данных (администратор + вопросы + вопросы эссе + 5 инвайт-токенов)
docker compose run --rm api ./api seed
```

Приложение запущено:
- Web: http://localhost:3000
- API: http://localhost:8080
- Проверка состояния: http://localhost:8080/health

Для запуска Telegram-бота:

```bash
# Добавьте TELEGRAM_TOKEN в .env, затем:
docker compose --profile full up -d --build
```

---

## Переменные окружения

Создайте `.env` в корне проекта (скопируйте из `.env.example`):

```env
# База данных
POSTGRES_DB=sjt
POSTGRES_USER=sjt
POSTGRES_PASSWORD=changeme

# Авторизация
JWT_SECRET=replace-with-random-string-at-least-32-chars

# AI-оценивание — поддерживается: "anthropic" (по умолчанию), "openai"
AI_PROVIDER=anthropic
AI_API_KEY=sk-ant-...
# AI_MODEL=              # необязательно — по умолчанию: anthropic=claude-sonnet-4-5, openai=gpt-4o

# CORS (истоки через запятую)
CORS_ORIGINS=http://localhost:3000

# Учётная запись администратора
ADMIN_EMAIL=admin@invisionu.kz
ADMIN_PASSWORD=admin123

# Telegram-бот (необязательно)
TELEGRAM_TOKEN=

# Web-фронтенд
PUBLIC_API_URL=http://localhost:8080
```

### Полный справочник переменных

| Переменная | Обязательна | По умолчанию | Описание |
|---|---|---|---|
| `POSTGRES_DB` | Нет | `sjt` | Имя базы данных PostgreSQL |
| `POSTGRES_USER` | Нет | `sjt` | Пользователь PostgreSQL |
| `POSTGRES_PASSWORD` | Да | — | Пароль PostgreSQL |
| `JWT_SECRET` | Да | — | HMAC-секрет (≥32 символов) |
| `AI_API_KEY` | Да | — | API-ключ Anthropic или OpenAI |
| `AI_PROVIDER` | Нет | `anthropic` | `anthropic` или `openai` |
| `AI_MODEL` | Нет | зависит от провайдера | Переопределение модели |
| `CORS_ORIGINS` | Нет | `http://localhost:3000` | Разрешённые источники через запятую |
| `ADMIN_EMAIL` | Нет | `admin@invisionu.kz` | Email администратора для сида |
| `ADMIN_PASSWORD` | Нет | `admin123` | Пароль администратора для сида |
| `PORT` | Нет | `8080` | HTTP-порт API |
| `JWT_EXPIRY_HOURS` | Нет | `24` | Время жизни access token |
| `JWT_REFRESH_DAYS` | Нет | `30` | Время жизни refresh token |
| `PUBLIC_API_URL` | Нет | `http://localhost:8080` | URL API для web-фронтенда |
| `TELEGRAM_TOKEN` | Только для бота | — | Токен от BotFather |

---

## Локальная разработка (без Docker)

### API

```bash
cd api
go run .               # запуск (миграции применяются автоматически)
go run . migrate       # только миграции
go run . seed          # заполнение: администратор + вопросы + вопросы эссе + инвайты
go test ./...          # тесты
```

### Бот

```bash
cd bot
go run .
```

### Web

```bash
cd web
npm install
npm run dev            # dev-сервер на http://localhost:3000
npm run build          # продакшн-сборка
npm test               # модульные тесты Jest
```

---

## Миграции базы данных

Миграции находятся в `api/internal/db/migrations/` и применяются автоматически при запуске. Они отслеживаются в таблице `schema_migrations` и выполняются в порядке имён файлов.

| Файл | Описание |
|---|---|
| `001_init.sql` | Основные таблицы: users, sessions, questions, attempts, answers, analyses, invites, essay_questions, essay_answers |
| `002_indexes.sql` | Индексы производительности |
| `003_constraints.sql` | Уникальные ограничения |
| `004_distance_traveled.sql` | Профиль бэкграунда + скорректированные баллы + столбцы оценок эссе |

---

## Справочник API

Все маршруты имеют префикс `/api/v1`. Защищённые маршруты требуют заголовок `Authorization: Bearer <token>`.

### Аутентификация
| Метод | Путь | Авторизация | Описание |
|---|---|---|---|
| POST | `/auth/register` | — | Регистрация по email/паролю |
| POST | `/auth/register/telegram` | — | Регистрация/вход через Telegram |
| POST | `/auth/login` | — | Вход, возвращает токены |
| POST | `/auth/refresh` | — | Обновление access token |
| POST | `/auth/logout` | ✓ | Инвалидация токена |

### Кандидат
| Метод | Путь | Авторизация | Описание |
|---|---|---|---|
| GET | `/profile` | ✓ | Получить свой профиль бэкграунда |
| POST | `/profile` | ✓ | Отправить профиль бэкграунда |
| GET | `/questions` | ✓ | Список вопросов SJT |
| GET | `/essays/questions` | ✓ | Список вопросов эссе |
| POST | `/attempts` | ✓ | Начать новую попытку |
| POST | `/attempts/:id/answers` | ✓ | Отправить ответы SJT (пакетно) |
| POST | `/attempts/:id/essays` | ✓ | Отправить ответы на эссе |
| POST | `/attempts/:id/complete` | ✓ | Завершить попытку, запустить оценивание |
| GET | `/analysis/:attempt_id` | ✓ | Проверить статус и результаты анализа |

### Комиссия / Администратор
| Метод | Путь | Роли | Описание |
|---|---|---|---|
| GET | `/candidates` | committee, admin | Список всех кандидатов |
| GET | `/candidates/:id` | committee, admin | Профиль кандидата + анализ |
| GET | `/candidates/:id/pdf` | committee, admin | Скачать текстовый отчёт |
| POST | `/admin/invites` | admin | Создать инвайт-ссылки |
| GET | `/admin/invites` | admin | Список инвайтов |
| DELETE | `/admin/invites/:id` | admin | Удалить инвайт |
| GET | `/admin/export/csv` | admin | Экспорт всех данных в CSV |
| GET | `/admin/stats` | admin | Статистика платформы |

---

## Структура тестирования

### SJT (100 вопросов)

Кандидаты ранжируют 4 варианта на каждый вопрос от 1 (Больше всего похоже на меня) до 4 (Меньше всего похоже на меня) по 10 лидерским компетенциям. Claude оценивает каждую компетенцию от 0 до 100.

### Эссе (5 вопросов)

После SJT кандидаты пишут развёрнутые ответы на 5 вопросов эссе, направленных на критическое мышление и лидерство. Claude оценивает каждое эссе по 4 критериям (0–100):
- **Критическое мышление** — глубина анализа, рассмотрение нескольких точек зрения
- **Аргументация** — структура, связность, доказательная база
- **Саморефлексия** — самоосознание, установка на рост
- **Конкретность** — конкретные примеры, реальные ситуации

---

## Distance Traveled

Перед тестом кандидаты заполняют краткий профиль бэкграунда (название школы, город). Механизм классифицирует бэкграунд в **коэффициент трудности** (0.0–1.0):

| Компонент | Вес |
|---|---|
| Тип школы (элитная / стандартная / сельская) | 45% |
| Регион (мегаполис / город / малый город / сельская местность) | 33% |
| Доступ к внеклассным занятиям (определяется по региону) | 22% |

**Формула корректировки:** `adjusted = raw + friction × 15 × (1 − raw/100)`

- Максимальная прибавка: 15 баллов при friction=1.0, score=0
- Балл 100 не корректируется
- Комиссия видит исходные (пунктиром) и скорректированные (сплошной линией) баллы на одной радарной диаграмме
- Кандидаты не видят корректировку и коэффициент трудности

---

## Предустановленные учётные записи

После выполнения `docker compose run --rm api ./api seed`:

| Email | Пароль | Роль |
|---|---|---|
| Задаётся через `ADMIN_EMAIL` | Задаётся через `ADMIN_PASSWORD` | admin |

По умолчанию: `admin@invisionu.kz` / `admin123`

Пять инвайт-токенов выводятся в stdout — передайте их кандидатам для регистрации.

---

## Make-команды

```
make dev          # Запуск всех сервисов, включая Telegram-бот
make dev-no-bot   # Запуск всех сервисов без Telegram-бота
make test         # Запуск всех тестов (Go API + бот + фронтенд)
make seed         # Заполнение базы данных (идемпотентно)
make lint         # go vet для api + bot
```

---

## Технологический стек

| Уровень | Технология |
|---|---|
| Бэкенд | Go 1.25, chi router |
| База данных | PostgreSQL 16 |
| Кэш / Очередь | Redis 7 |
| AI-оценивание | Anthropic Claude / OpenAI GPT (настраивается) |
| Фронтенд | Next.js 14, Tailwind CSS, Recharts |
| Бот | go-telegram-bot-api v5 |
| Авторизация | JWT (HMAC-SHA256) |
| Контейнеризация | Docker + Docker Compose |
