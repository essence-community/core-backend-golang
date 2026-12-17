# Proposal

## Why

В `share/plugin` есть типы Event и Scheduler, но загрузчик `.so` считает их неизвестными и прерывает старт. В Node отдельные процессы читают конфиг событий и расписаний, вызывают `init` и для включённого расписания крутят cron. Конкретных плагинов уведомлений в Go нет, и без рантайма их некуда ставить.

## What Changes

- Модуль `share`: интерфейсы Event и Scheduler, заготовки `NewNullInit*` и заглушки экземпляров `NullEventPlugin` / `NullSchedulerPlugin` по образцу `NullProviderPlugin`.
- Модуль `ungate`: принимать эти `.so`, поднимать экземпляры из YAML `plugin.event` и `plugin.scheduler`. Ошибка `init` одного плагина пишется в лог и не останавливает остальные.
- У планировщика поля `cron` и `enable`. Включённый с непустым cron вызывает `execute` по расписанию. `enable: false` и пустой cron задачу не ставят. `Destroy` снимает задачу при остановке.
- Необязательная секция `shedlock` на записи планировщика. Без неё выполнение идёт без блокировки. С ней `execute` только после захвата строки в Postgres; после выполнения строка этого `name` и хоста удаляется.

## Capabilities

### New Capabilities

- `event-runtime`: загрузка и `init` event-плагинов из конфига
- `scheduler-runtime`: cron включённых scheduler-плагинов

### Modified Capabilities

## Impact

- `share/plugin` (интерфейсы рядом с `manager.go`).
- `ungate/plugin` (разбор `.so` и карты запущенных экземпляров).
- Зависимость `ungate`: `github.com/robfig/cron/v3`. В стандартной библиотеке парсера cron нет.
- Конфиг по форме `plugin.context`: `name`, `plugin`, `parameter`; у расписания ещё `cron`, `enable` и необязательный `shedlock` (`db.dataSource`, `table`, `idField`, `hostField`, `dateField`, `lockInterval`).

## Вне скоупа

- Сами плагины Node: `CorePgNotification`, `CorePgSemaphore`, `CorePgLocalization`, `CheckEssenceUpdatePG`, Oracle-события, `ReloadProvider`.
- Отдельный процесс и кластерные сообщения `startedEventNode`.
- Чтение расписания из таблиц Property / TypeORM. В Go плагины задаются YAML.
- Загрузчик Windows (`manage_windows.go` остаётся заглушкой).
