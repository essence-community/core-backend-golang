# Design

## Context

См. proposal.md. `PluginType` уже содержит Event и Scheduler, но `PluginInit` не умеет их создавать, а `manage_unix.go` на неизвестном типе возвращает ошибку и роняет загрузку всего каталога. Экземпляры context/data/provider поднимаются лениво из YAML при первом запросе. События и cron должны жить с старта процесса: ленивый подъём их не запустит.

Конфиг остальных плагинов: массив, поля `name`, `plugin`, `disable`, `parameter`.

## Goals / Non-Goals

**Goals:**

- Принять `.so` этих типов и запустить записи YAML в том же процессе, что HTTP.

**Non-Goals:**

- Отдельный процесс, кластер, Windows-загрузчик, конкретные event-плагины Node.

## Decisions

1. В `share/plugin` интерфейсы `EventPlugin` (`Name`, `Init(reload bool) error`, `Destroy() error`) и `SchedulerPlugin` (то же плюс `Execute()`). Заготовки `NewNullInitEventPlugin` / `NewNullInitSchedulerPlugin` по образцу data. Экземпляры-заглушки `NullEventPlugin` и `NullSchedulerPlugin` по образцу `NullProviderPlugin`: поля `name` и `param`, пустые методы. `PluginInit` получает два метода. У существующих `NullInitPlugin` недостающие функции — ошибка `unimplemented`, как у остальных типов.
2. `manage_unix.go` кладёт `.so` в две новые карты. Неизвестный тип по-прежнему ошибка.
3. Старт не ленивый. После `LoadRouterContext` → `PluginManager.Init()` отдельный вызов поднимает `plugin.event` и `plugin.scheduler`. Ошибка одной записи: `zap.L().Error` и продолжить. `disable: true` — пропуск.
4. Cron — `github.com/robfig/cron/v3` в модуле `ungate`. Парсер с секундами по желанию: 5 полей — стандарт, 6 — с секундами. Один cron-раннер на процесс. `enable` отсутствует — считать false, чтобы пустой YAML не начал стрелять каждую минуту.
5. Остановка: у HTTP-сервера сейчас `ListenAndServe` блокирует `main` до ошибки. Повесить снятие задач на сигнал контекста, который отменяет сервер, и в этом же месте вызвать `Destroy`. Без сигнала `Destroy` не вызовется при `kill -9`; для SIGINT/SIGTERM этого достаточно.
6. `Execute` планировщика не должен ронять процесс. Паника внутри — не ловить сверх того, что делает библиотека cron; ошибку `Execute` плагин пишет сам. Рантайм только вызывает метод.
7. `shedlock` читается с записи `plugin.scheduler`. Нет секции — блокировки нет. Поля: `db.dataSource`, `table`, `idField`, `hostField`, `dateField`, `lockInterval` (нет или пусто — `5m`). Идентификатор блокировки — `name` записи, держатель — hostname. `idField` должен быть UNIQUE. Захват: `INSERT ... ON CONFLICT` в Postgres; тот же хост продлевает строку, чужой проходит, только если дата старше интервала. После `Execute` — `DELETE` строки с этим `name` и этим хостом. Неполный конфиг, кривой идентификатор или источник не Postgres: лог и задачу не ставить. Ошибка захвата: лог, `Execute` не вызывать. Ошибка снятия: лог, выполнение уже прошло.
8. `FlatMapToValue` возвращает само значение, не указатель. Иначе `GetString` и `GetBool` на элементах `GetConfigArray` не совпадают с YAML, и `disable`, `enable`, `cron`, `shedlock` не читаются.

## Risks / Trade-offs

- [События делят процесс с HTTP] → долгий `Init` задерживает старт. Это приемлемо, пока нет отдельных нод. Вынос в процесс — когда появится плагин с вечным циклом, который нельзя прервать.
- [Гонка `Execute` и `Destroy`] → cron останавливается до `Destroy`, новые тики не стартуют.

## Migration Plan

Пока массивов в YAML нет, поведение HTTP не меняется, кроме того что `.so` нового типа больше не валит загрузчик. Откат — не ставить такие `.so` и не писать секции конфига.

## Open Questions

Нет.
