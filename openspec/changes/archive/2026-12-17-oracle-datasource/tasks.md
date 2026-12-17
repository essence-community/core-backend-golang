# Tasks

## 1. share

- [x] 1.1 В `share/db` неизвестный `type` и Oracle без `connectString` возвращают ошибку; `AddDataSource` не кладёт nil в карту. Проверка: `go test` в `share` на эти два случая и на повторный `GetDataSource` после ошибки.
- [x] 1.2 Добавить `github.com/sijms/go-ora/v2` и `share/db/oracle.go`: пул (`poolMax` 5, `poolMin` 0), `queryTimeout`, `:name` → позиционные бинды, методы `DataSource` и `Connection`. Проверка: тест разбора `:id` в комментарии и в теле; тест таймаута и размеров пула на собранном конфиге без сети. `go test` в `share`.
