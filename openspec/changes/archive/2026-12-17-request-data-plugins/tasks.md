# Tasks

## 1. plugins/pq_default_pagination

- [x] 1.1 Модуль, `go.work`, Data-плагин `pq_default_pagination`. `AfterInitQueryPerform` оборачивает непустой sql и не трогает макросы и прочие действия. Проверка: `go test` в модуле на sql, пустое тело и не-sql.

## 2. plugins/json_row_column_extractor

- [x] 2.1 Модуль, `go.work`, Data-плагин `json_row_column_extractor`. Распаковка первой колонки из `columns`, массив в несколько строк, битый JSON как есть, `extractSingleColumn`, код Break без чтения канала. Проверка: `go test` в модуле на эти случаи.
