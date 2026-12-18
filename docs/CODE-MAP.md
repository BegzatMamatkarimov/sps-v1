# Карта кода: что где реализовано и что где будет

Короткая справка для разработчика и автора диплома. Реализованное проверено по коду на 2026-12-03; блоки «будет» — **наброски, в коде их ещё нет**. Подробности: `docs/architecture.md`, `docs/api.md`, `docs/thesis-notes/`.

## 1. Как устроен репозиторий
```
backend/    Go API
  cmd/api            точка входа: serve | migrate | seed
  internal/handler   HTTP: разбор запроса, проверка полей, ответ (один файл на область)
  internal/service   сценарии: владение ресурсом, транзакции, сбор данных
  internal/domain    чистые формулы: итог, GPA, посещаемость, риск, рейтинг, баллы
  internal/store     код sqlc (генерируется из queries/*.sql, руками не править)
  internal/ai        провайдеры ИИ, цепочка с запасным вариантом, инструменты, цикл ответа
  internal/seed      демо-данные
  migrations/        goose-миграции (0001…0005)
  queries/           SQL для sqlc
frontend/   React: src/{api,components,features,i18n,mocks,lib,styles}, e2e/ (Playwright)
docs/       спецификации, отчёты этапов, заметки для диплома
scripts/    smoke-проверки, скриншоты, запуск e2e, загрузка демо-данных в Docker
```
Зависимости вниз: `handler → service → store / domain`. Домен ни от чего не зависит.

## 2. Что реализовано и где
| Возможность | Бэкенд | Фронтенд | Главные эндпоинты |
|---|---|---|---|
| Вход, роли, профиль | `handler/auth.go`, `service/auth.go`, `internal/auth` | `features/auth`, `features/profile` | `POST /auth/login`, `GET/PATCH /me` |
| Успеваемость студента | `service/performance*.go`, `domain/{scores,gpa,attendance,risk,rating}.go` | `features/student` | `GET /student/summary`, `/grades`, `/attendance`, `/rating`, `/gpa-trend` |
| Достижения и хакатоны | `service/achievements.go`, `files.go`, `domain/points.go` | `features/achievements` | `/achievements`, `/uploads` |
| Проверка эдвайзером | `service/reviews.go`, `handler/reviews.go` | `features/advisor/ReviewsPage.tsx` | `GET /advisor/reviews`, `POST /achievements/{id}/review` |
| Мероприятия | `service/events.go` | `features/events` | `/events` |
| ИИ-ассистент | `internal/ai/*`, `handler/ai.go`, `service/chat.go` | `features/assistant` | `/ai/sessions`, `POST /ai/sessions/{id}/messages` (SSE) |
| Кабинет преподавателя | `service/teacher*.go` | `features/teacher` | `/teacher/offerings…`, `/teacher/at-risk` |
| Кабинет эдвайзера | `service/staff.go` | `features/advisor`, `features/staff` | `/advisor/overview`, `/advisor/students`, `/advisor/rating`, `/students/{id}` |
| Кабинет деканата | `service/dean.go` | `features/dean` | `/dean/analytics`, `/dean/students`, `/dean/groups` |
| Права доступа | `auth.RequireRole`, проверка владения в сервисах, `handler/rbac_*_test.go` | `app/guards.tsx` | — |
| Запуск | `backend/Dockerfile`, `docker-compose.yml`, `Makefile` | `frontend/Dockerfile`, `nginx.conf` | `make up` |

### Пример 1. Подключение областей в роутер (`backend/internal/handler/routes.go`)
Одна строка на область; новая область = новый `Register…` и строка здесь.
```go
r.Route("/api/v1", func(r chi.Router) {
    RegisterHealth(r, pinger(d))
    RegisterAuth(r, d)
    RegisterStudent(r, d)
    RegisterAchievements(r, d)
    RegisterUploads(r, d)
    RegisterReviews(r, d)
    RegisterEvents(r, d)
    RegisterAI(r, d)
    RegisterTeacher(r, d)
    RegisterStaff(r, d)
    RegisterDean(r, d)
})
```

### Пример 2. Формула итога (`backend/internal/domain/scores.go`)
Чистая функция без базы; веса приходят из настроек (`settings.score_weights`), а не из кода.
```go
// Total exists only when all three components are present.
func Total(rk1, rk2, exam *float64, w Weights) *int {
    if rk1 == nil || rk2 == nil || exam == nil {
        return nil
    }
    t := roundHalfUp(w.RK1**rk1 + w.RK2**rk2 + w.Exam**exam)
    return &t
}
```

### Пример 3. Инструмент ассистента, привязанный к роли (`backend/internal/ai/tools_student.go`)
Модель получает только инструменты своей роли и не передаёт идентификаторы пользователей.
```go
{
    Name:   "get_my_rating",
    Schema: json.RawMessage(`{"type":"object","properties":{"scope":{"type":"string","enum":["group","course"]}}}`),
    Roles:  student, // инструмент вне роли для модели «неизвестен»
    Run: func(ctx context.Context, a auth.Actor, args json.RawMessage) (any, error) {
        return myRating(ctx, s, a, args)
    },
},
```

### Пример 4. Запасной провайдер (`backend/internal/ai/chain.go`)
```go
for _, p := range c.providers {            // gemini → groq → openrouter → mock
    s, err := c.try(ctx, p, req)           // ждёт первый фрагмент до 30 секунд
    if err == nil {
        return s, nil
    }
    slog.Warn("ai provider failed, trying the next one", "provider", p.Name(), "err", err)
}
return nil, fmt.Errorf("%w: %w", ErrUnavailable, errors.Join(failures...))
```

### Пример 5. Запрос данных на фронтенде (`frontend/src/api/teacher.ts`)
Ключ запроса `[функция, ресурс, параметры]`; серверное состояние живёт только в TanStack Query.
```ts
export function useTeacherOfferings(semesterId?: string) {
  return useQuery({
    queryKey: ['teacher', 'offerings', { semesterId: semesterId ?? 'current' }],
    queryFn: async () =>
      (await request<{ items: OfferingSummary[] }>('GET', `${API}/teacher/offerings…`)).items,
  })
}
```

## 3. Что будет и где это появится (наброски)
| ID | Что | Где появится в коде | Что менять |
|---|---|---|---|
| F1 | Админка деканата: пользователи, группы, предметы, настройки | `service/admin.go`, `handler/admin.go`, `queries/admin.sql`; `frontend/src/features/dean/admin/*` | новые эндпоинты `/dean/users`, `/dean/settings`; настройки уже читаются из `settings`, нужен только экран записи |
| F2 | Импорт из Excel | `service/import.go`, `handler/import.go`; `features/dean/import/*` | загрузка xlsx, предпросмотр, ошибки по строкам; библиотека `excelize` (внести в `architecture.md#stack`) |
| F3 | Переводы kk и en | `frontend/src/i18n/locales/kk/*.json`, `en/*.json` | переведено (этап F-F); новые ключи переводить по `docs/i18n-glossary.md`; тесты `locales.test.ts` проверяют ключи, подстановки и долю непереведённого |
| F4 | Расписание | миграция `0006_schedule.sql`, `service/schedule.go`, `features/schedule` | таблица слотов, недельный вид |
| F5 | Выбор модели в чате, статус провайдеров | `internal/ai/chain.go` (имя провайдера в запросе), `features/assistant/Composer.tsx` | параметр `provider` в сообщении, `GET /dean/ai/status` |
| F6 | Рекомендации мероприятий | `internal/ai/tools_student.go` (инструмент `recommend_events`), `service/recommend.go` | теги мероприятий × сильные предметы студента |
| F7 | ML-модель риска | `internal/domain/risk.go` + `internal/risk/ml/*` | поле `method: RULES | ML` в `Risk`, сравнение с правилами |
| F8 | Отчёты PDF/Excel | `service/reports.go`, `handler/reports.go` | выгрузка ведомости, отчёта по группе, портфолио |
| F9 | Уведомления | миграция `notifications`, `service/notify.go`, `features/notifications` | события: результат проверки, смена риска, новое мероприятие |
| — | Обновление дизайна | `frontend/src/styles/tokens.css`, `frontend/src/components/*`, `docs/design-system.md` | см. ниже |

### Набросок 1 (F1). Запись настроек
Сегодня настройки только читаются (`service/performance_config.go`); для экрана добавится запись с проверкой.
```go
// НЕ РЕАЛИЗОВАНО. PUT /dean/settings/{key}: значение проверяется той же функцией, что и при чтении.
func (s *Admin) SetSetting(ctx context.Context, a auth.Actor, key string, value json.RawMessage) error {
    if err := requireDean(a); err != nil {
        return err
    }
    if err := validateSetting(key, value); err != nil { // веса суммируются в 1, пороги в 0…100 и т.д.
        return httpx.ErrValidation{Fields: map[string]string{"value": "invalid"}}
    }
    return s.q.UpsertSetting(ctx, store.UpsertSettingParams{Key: key, Value: value})
}
```

### Набросок 2 (F4). Таблица расписания
```sql
-- НЕ РЕАЛИЗОВАНО. migrations/0006_schedule.sql
create table schedule_slots (
    id          uuid primary key default gen_random_uuid(),
    offering_id uuid not null references offerings (id) on delete restrict,
    weekday     int  not null check (weekday between 1 and 7),
    starts_at   time not null,
    ends_at     time not null check (ends_at > starts_at),
    room        text,
    created_at  timestamptz not null default now()
);
create index schedule_slots_offering_idx on schedule_slots (offering_id);
```

### Набросок 3 (F6). Новый инструмент ассистента
```go
// НЕ РЕАЛИЗОВАНО. Добавляется в studentTools; регистрация и права уже работают через Registry.
{
    Name:        "recommend_events",
    Description: "Upcoming events that fit the student's strong subjects and tags.",
    Schema:      json.RawMessage(noArgs),
    Roles:       student,
    Run: func(ctx context.Context, a auth.Actor, _ json.RawMessage) (any, error) {
        return s.Recommend.ForStudent(ctx, a) // сервис проверяет владение сам
    },
},
```

### Набросок 4 (F7). Метод оценки риска
```go
// НЕ РЕАЛИЗОВАНО. domain.Risk получает поле Method; контракт API расширяется обратно совместимо.
type Risk struct {
    Level   RiskLevel
    Score   int
    Reasons []string
    Method  string // "RULES" сегодня по умолчанию, "ML" после F7
}
```

### Набросок 5. Обновление дизайна
Цвета, радиусы и шрифты берутся только из токенов, поэтому смена внешнего вида начинается с одного файла.
```css
/* frontend/src/styles/tokens.css — менять здесь, компоненты не трогать */
:root {
  --brand: 243 75% 59%;      /* фирменный цвет вуза */
  --success: 142 71% 28%;
  --radius: 0.5rem;          /* более мягкие или более строгие углы */
}
```
Дальше по плану: фирменный стиль и шрифты, анимации (баллы, рост в рейтинге), значки и ленты достижений (`features/achievements`), иллюстрации пустых состояний (`components/EmptyState.tsx`), персонализация темы (`features/profile`). Любое изменение проверяется аудитом контраста и страниц (`frontend/e2e/audit/pages.spec.ts`).

## 4. Как проверить, что описанное верно
```bash
make check                          # линтер и все тесты
make stack-up && make smoke         # проверка API с эталонными цифрами
make e2e                            # сквозной сценарий в браузере
```
Тест `backend/internal/handler/rbac_coverage_test.go` падает, если эндпоинт появился без строки в матрице доступа, поэтому любой новый блок из раздела 3 сразу требует описать права.
