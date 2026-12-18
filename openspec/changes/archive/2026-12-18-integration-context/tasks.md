# Tasks

## 1. plugins/integration_context

- [x] 1.1 Модуль `plugins/integration_context`, `replace share`, строка в `go.work`, `var Plugin` типа Context с именем `integration_context`. Конструктор требует `db.dataSource` и тип postgres или oracle. Проверка: `go test` в модуле — нет ключа, источник не открывается или тип чужой, конструктор возвращает ошибку.
- [x] 1.2 `InitContext`: поиск без учёта регистра, metadata `interface` с `ck_id` в нижнем регистре, результат `nil`. Провайдер, действие, сессия, `AUTH_DENIED` и `NOTFOUND_QUERY` по спеке. Ошибка источника не подменяется. Проверка: `go test` с подставным источником.
- [x] 1.3 Тело и снимок. Оба типа пишут обход `s_it.t_interface` вверх по `ck_parent`: Postgres — рекурсивный CTE, Oracle — `CONNECT BY`. `auth` из снимка — `cc_request`. Промах и `disableCache` для `auth` пишут обход, повтор после промаха — `cc_request`. Снимок подменяется только после успешного `Init`, ошибка повторной загрузки оставляет прежний. Проверка: `go test` в `plugins/integration_context` на обе ветки типа.
