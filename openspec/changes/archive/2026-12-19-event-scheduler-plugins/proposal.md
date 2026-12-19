# Proposal

## Why

Рантайм уже поднимает типы Event и Scheduler, а сервиса уведомлений достаточно, чтобы доставить текст и маску внутри процесса. Самих плагинов из `events` и `schedulers` форка в `plugins/` нет: строки `t_notification`, семафор, локализация и история страниц никуда не доходят, а провайдер по cron не пересоздаётся.

## What Changes

- Пять модулей в `plugins/`, запись в `go.work`, экспорт `var Plugin`. Имена: `core_notification`, `core_semaphore`, `core_localization`, `check_essence_update`, `reload_provider`.
- Пары Postgres/Oracle — один плагин. Ветка выбирается по `GetType()` источника. Эталон поведения — Postgres: `LISTEN events`, разбор payload и клиентские события как у `CorePgNotification` и `CorePgSemaphore`.
- `core_notification` и `core_semaphore` для Oracle не подписываются на изменение таблицы: драйвер такой подписки не даёт. Oracle-ветка опрашивает те же таблицы с интервалом Postgres-эталона и читает строки своим SQL.
- События вызывают уже существующие отправку, список пользователей, отправку всем и флаг маски внутри процесса. `check_essence_update` заново читает снимок контекста essence с кэшем. `reload_provider` снимает поднятый экземпляр провайдера, следующий запрос создаёт его снова.
- Источник БД — `share/db` и `db.dataSource`. Лог — `zap`.

## Capabilities

### New Capabilities

- `core-notification`: оповещения из `t_notification` подключённым пользователям, Postgres и Oracle
- `core-semaphore`: маска технических работ по `t_semaphore`, Postgres и Oracle
- `core-localization`: рассылка изменения `t_localization` всем соединениям
- `check-essence-update`: новые строки `t_page_update_history` перечитывают снимок essence
- `reload-provider`: cron снимает экземпляр провайдера контекста

### Modified Capabilities

- `essence-context-cache`: снимок и запомненные результаты query перечитываются по запросу перезагрузки, не только при повторном `Init`

## Impact

- Новые модули `plugins/core_notification_event`, `plugins/core_semaphore_event`, `plugins/core_localization_event`, `plugins/check_essence_update_event`, `plugins/reload_provider_scheduler`.
- `share`: вызовы уведомлений, маски, перезагрузки снимка и сброса провайдера, которые регистрирует `ungate`. `share/db` отдаёт `LISTEN` для Postgres. Плагин `ungate` не импортирует.
- `plugins/essence_context` и `ungate/plugin`: перезагрузка снимка и сброс экземпляра провайдера.
- Предположение: клиентские события и статусы `cl_sent` совпадают с Postgres-плагинами Node. Oracle-ветка отличается только SQL чтения и способом пробуждения.

## Вне скоупа

- Кластер, `sendProcess`, `sendServerAdminCmdAll` и рассылка на другие узлы.
- Подписка Oracle CQN и отдельный модуль на каждый тип источника.
- Отказ обычного HTTP, пока маска включена.
- Прямые параметры подключения Node (`connectString`, `user`, `password`) вместо `db.dataSource`.
- Новый логгер, ORM или тип плагина.
