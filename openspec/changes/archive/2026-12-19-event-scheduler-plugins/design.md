# Design

## Context

См. proposal.md. `StartRuntime` поднимает `plugin.event` и `plugin.scheduler` после маршрутов и сервиса уведомлений. Плагин собирается отдельно и видит только `share`. `share/db` умеет запросы, но не `LISTEN`. У `go-ora` нет подписки на изменение таблицы. Экземпляр провайдера лежит в `initedProviderPlugins` по ключу контекст и имя. Снимок essence перечитывается в `Init(true)`.

## Goals / Non-Goals

**Goals:**

- Один модуль на пару Postgres/Oracle, ветка по `GetType()`.
- Наблюдаемое поведение Postgres совпадает с Node. Oracle повторяет клиентский результат Postgres и читает свои таблицы запросом.

**Non-Goals:**

- Кластер и CQN. Отдельный `.so` на Oracle.

## Decisions

1. Папки модулей: `core_notification_event`, `core_semaphore_event`, `core_localization_event`, `check_essence_update_event`, `reload_provider_scheduler`. Имена в YAML: `core_notification`, `core_semaphore`, `core_localization`, `check_essence_update`, `reload_provider`. Тип Event у первых четырёх, Scheduler у последнего. Заготовка `NewNullInitEventPlugin` / `NewNullInitSchedulerPlugin`. Отдельные модули `core_oracle_*` отвергнуты: источник уже несёт тип.
2. `share/db` получает слушатель Postgres: отдельное соединение, `LISTEN events`, callback с текстом уведомления. Плагин не берёт `pgx` сам. Oracle-слушатель не добавляется.
3. В `share` узкий набор функций, которые `ungate` регистрирует при старте: список пользователей, отправка, отправка всем, маска, перезагрузка снимков essence, сброс провайдера. Пока функция не зарегистрирована, вызов — пустой список или ошибка в лог плагина. Импорт `ungate` из `.so` отвергнут: у плагина свой модуль.
4. Postgres-оповещение читает `pkg_json_notification.f_get_notification` и пишет статус через `f_modify_notification`, как Node. Oracle читает неотправленные строки `t_notification` в окне `cd_st`/`cd_en` для тех же пользователей и пишет статус тем же `f_modify_notification`. Клиентский JSON и `cl_sent` 2 или 0 — как у Postgres-эталона, не `cl_sent` 1 из `CoreOracleNotification`.
5. Семафор на старте читает `GUI_blocked`. Postgres дальше берёт `cn_value` из payload `t_semaphore`. Oracle раз в 5 секунд повторяет тот же `select`. Интервал 5 секунд — значение `timeoutTimer` эталона оповещений: у семафора Node своего периода нет.
6. Локализация только Postgres: payload `t_localization` уходит всем соединениям. Oracle-пары в `events` нет.
7. Проверка страниц хранит отметку времени источника. Выборка `s_mt.t_page_update_history` с `ct_change` позже отметки. Есть строки — `ungate` вызывает `Init(true)` у уже поднятых контекстов essence. Таймер в миллисекундах, как `setTimeout` Node. `enableListen` по умолчанию ложь.
8. `reload_provider` вызывает `Destroy` найденного провайдера и удаляет ключ. Следующий `GetProviderPlugin` создаёт экземпляр снова. Нет ключа — выход без ошибки.
9. Обрыв слушателя Postgres: лог и повтор `Init` через 15 секунд, как `reload` Node. `Destroy` останавливает таймер и закрывает слушатель.
10. Тесты плагинов подменяют источник и функции `share`. Живые Postgres и Oracle для приёмки не нужны. `go test` в модуле плагина и в затронутых `share`, `ungate`, `essence_context`.

## Risks / Trade-offs

- [Oracle узнаёт о строке с задержкой опроса] → период оповещения `timeoutTimer`, семафора 5 секунд. Подписку не обещаем.
- [Два процесса] → список соединений локален, как у сервиса уведомлений.
- [Снимок перечитывается целиком] → Node тоже перезагружает все таблицы кэша, частичный ключ из `startDate` обработчик не использовал.

## Migration Plan

Пока в YAML нет новых записей `plugin.event` и `plugin.scheduler`, старт прежний. Откат — убрать записи и `.so`.

## Open Questions

Нет.
