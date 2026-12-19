# Tasks

## 1. Общие вызовы

- [x] 1.1 В `share/db` слушатель Postgres `LISTEN events` отдаёт текст уведомления и закрывается по запросу. Источник Oracle этот вызов не получает. Проверка: `go test` в `share` на разборе вызова и отказе для не-Postgres, без живой базы если слушатель подменяется.
- [x] 1.2 В `share` функции списка пользователей, отправки, отправки всем, маски, перезагрузки снимков essence и сброса провайдера. До регистрации вызов не падает: список пуст, остальное пишет отказ. Проверка: `go test` в `share`.

## 2. Регистрация в процессе

- [x] 2.1 `ungate` при старте регистрирует функции из 1.2 на сервис уведомлений, поднятые контексты essence и `PluginManager`. Перезагрузка вызывает `Init(true)` только у essence с кэшем. Сброс вызывает `Destroy` и убирает ключ провайдера. Проверка: `go test` в `ungate`.
- [x] 2.2 Повторный `Init(true)` контекста essence с кэшем заново читает снимок и очищает результаты query. Проверка: `go test` в `plugins/essence_context`.

## 3. Плагины событий

- [x] 3.1 Модуль `plugins/core_notification_event`, `go.work`, тип Event. Postgres слушает `t_notification`, Oracle опрашивает таблицу. Пустой список пользователей таблицу не читает. Текст, `export_excel`, `reloadpageobject` и `cl_sent` 2 или 0 — по спеке. Проверка: `go test` в модуле.
- [x] 3.2 Модуль `plugins/core_semaphore_event`, `go.work`, тип Event. Старт читает `GUI_blocked`, нет строки — повтор. Postgres слушает `t_semaphore`, Oracle опрашивает раз в 5 секунд. Проверка: `go test` в модуле.
- [x] 3.3 Модуль `plugins/core_localization_event`, `go.work`, тип Event. Сообщение `t_localization` уходит всем соединениям, другая таблица — нет. Проверка: `go test` в модуле.
- [x] 3.4 Модуль `plugins/check_essence_update_event`, `go.work`, тип Event. Отметка времени, выборка истории, перезагрузка снимка, таймер 5000 мс, слушатель только при `enableListen`. Проверка: `go test` в модуле.

## 4. Планировщик

- [x] 4.1 Модуль `plugins/reload_provider_scheduler`, `go.work`, тип Scheduler. Выполнение сбрасывает поднятый провайдер `providerName` контекста `contextName`. Нет экземпляра — без ошибки. Проверка: `go test` в модуле.
