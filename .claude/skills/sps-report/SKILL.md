---
name: sps-report
description: Writes the Russian stage report docs/reports/S<N>.md and updates docs/reports/STATUS.md. Use at the end of every stage (in /stage-review) and when an /auto run stops early.
---
# Stage report

Inputs: `docs/reports/logs/S<N>-*.md` (task journals), `git log` of the stage, L2 results (`docs/verification.md`), reviewer findings. Write in Russian, plain words, no marketing. Max ~120 lines.

File `docs/reports/S<N>.md`:
```
# Этап S<N>: <цель этапа> — <✅ готов | ⚠️ готов с замечаниями | ❌ остановлен>
Дата: <YYYY-MM-DD HH:MM> · Ветка: <branch> · PR: <link or "не создан"> · Режим: <по шагам | дорожки B/F/X | авто>

## Итог в двух словах
<2–3 предложения: что теперь умеет система>

## Задачи
| Задача | Статус | Где в коде | Тесты |
|---|---|---|---|
| S<N>-01 <название> | ✅ / ⚠️ / ❌ | `путь/файл.go`, `...tsx` | +N |
(every task of the stage, none skipped)

## Проверка
- Автотесты: <passed>/<total>, покрытие domain <x>%
- Smoke API: <ok>/<total> проверок; эталонные цифры: <совпали / что не совпало>
- Браузер: <пройдено N шагов / недоступен (почему)>; скриншоты: `docs/reports/screenshots/S<N>/` (<список 3–5 главных>)
- Ревью: <число замечаний по уровням>, исправлено <n>

## Сбои и исправления
| Что сломалось | Где обнаружено (тест / smoke / браузер / ревью) | Причина | Как исправлено (коммит) |

## Не сделано / проблемы
<what is missing or known broken, with reason; "нет" if nothing>

## Допущения (решено без тебя)
<each decision taken autonomously: question → chosen option → why; where to change it>

## Проверь сам (5–10 минут)
1. <команды или ссылка Vercel>
2. <вход под ... → что нажать → что должно быть видно, конкретные цифры>

## Дальше
<next stage and what it brings; anything the owner must do first (keys, merge PR)>
```

Then update `docs/reports/STATUS.md`: the stage table (status, date, report link, PR), the overall progress `<done>/<total tasks in progress.md>`, and «Сейчас / Следующий шаг / Нужно от тебя».
