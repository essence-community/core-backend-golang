# Tasks

## 1. share

- [x] 1.1 Интерфейсы `EventPlugin` и `SchedulerPlugin`, методы на `PluginInit`, `NewNullInitEventPlugin` и `NewNullInitSchedulerPlugin`. Проверка: `go test` в `share` — заготовка чужого типа возвращает `unimplemented`.
- [x] 1.2 `NullEventPlugin` и `NullSchedulerPlugin` по образцу `NullProviderPlugin`: `name`, `param`, пустые `Init` и `Destroy`, у планировщика пустой `Execute`.

## 2. ungate

- [x] 2.1 `manage_unix.go` принимает оба типа в отдельные карты. Проверка: тест разбора типа без `.so` (функция регистрации по `PluginType`) не возвращает «unknown» для Event и Scheduler. `go test` в `ungate`.
- [x] 2.2 Старт `plugin.event` и `plugin.scheduler` после загрузки каталога: `disable` пропускает, ошибка `Init` логируется и не обрывает список, `Destroy` на остановке. Проверка: тест на двух записях, вторая падает.
- [x] 2.3 Cron `github.com/robfig/cron/v3`: `enable: true` и валидный cron вызывает `Execute`; пустой cron, `enable` ложен и кривой cron задачу не ставят; остановка снимает задачу до `Destroy`. Проверка: тест с cron из шести полей с секундой и с `* * * * *`, без ожидания реальной минуты — дернуть распарсенное расписание и ручной тик. `go test` в `ungate`.
- [x] 2.4 `shedlock` на записи планировщика: нет секции — выполнение без блокировки; свободная строка даёт `Execute` и затем `DELETE` этого `name` и хоста; чужой хост с живой датой выполнение не вызывает; не Postgres или битый конфиг — лог и задача не ставится. Проверка: `go test` в `ungate`.
