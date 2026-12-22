# Практическая работа № 6. PostgreSQL, SQL и связанные таблицы

## Выполнено
- Подключен  PostgreSQL и проверена база.
- Настроены схема, ключи и ограничения.
- Добавление исходных данных.
- Изменения в транзакции.
- Автоматические проверки ограничений.

## Запуск программы

Откройте терминал в папке проекта, где находятся `go.mod`.
Готовые SQL запросы запускаются коммандами:

```text
psql -X -v ON_ERROR_STOP=1 -U postgres -d tasks_lab -f sql/practice-06/01_schema.sql
psql -X -v ON_ERROR_STOP=1 -U postgres -d tasks_lab -f sql/practice-06/02_seed.sql
psql -X -v ON_ERROR_STOP=1 -U postgres -d tasks_lab -f sql/practice-06/03_select.sql
psql -X -v ON_ERROR_STOP=1 -U postgres -d tasks_lab -f sql/practice-06/04_mutations.sql
psql -X -v ON_ERROR_STOP=1 -U postgres -d tasks_lab -f sql/practice-06/05_verify.sql
psql -X -v ON_ERROR_STOP=1 -U postgres -d tasks_lab -f sql/practice-06/06_assert_constraints.sql
> 
```

## Назначение таблиц
- `projects` — id (PK); name (UNIQUE); created_at   .
- `tasks` — id (PK); project_id (FK); title; status; priority; created_at  .
- Одна задача принадлежит одному проекту, у проекта много задач.

## Проверенные данные
Результат JOIN:

|  ID | Задача             | Проект           | Статус | Приоритет |
| --: | ------------------ | ---------------- | ------ | --------: |
|   2 | Написать API       | Учебный бэкенд   | new    |         2 |
|   3 | Изучить Go         | Учебный бэкенд   | done   |         2 |
|   4 | Настроить Flutter  | Мобильный клиент | done   |         2 |
|   5 | Протестировать API | Мобильный клиент | new    |         1 |

## Что осталось сделать

Обязательные задания сделаны.

Проверено: проект запускается локально, задачи сохраняются после перезапуска.

