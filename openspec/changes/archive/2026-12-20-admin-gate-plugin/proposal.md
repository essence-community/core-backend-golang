# Proposal

## Why

В Go-шлюзе нет admin gate из `server/src/http/admingate`: UI админки не читает списки контекстов, провайдеров и сессий и не собирает форму настроек. Node берёт эти данные из локальных таблиц Property; в Go источник — глобальный `share.GetConfig`.

## What Changes

- Модуль `plugins/admin_gate_provider` — провайдер `admin_gate`. Он обслуживает запросы AdminGate, кроме Riak/S3: списки, формы настроек, `modify` и команды сброса.
- Списки и запись идут в глобальный конфиг процесса: `plugin.context`, `plugin.provider`, `plugin.data`, `plugin.event`, `plugin.scheduler`, `cluster.servers`. Файл YAML на диск не пишется.
- `share` получает описание параметров плагина и `InitParams` по схеме `ICCTParams` и `initParams`. Форма настроек строится из этого описания.
- Пользователи, сессии и рассылка команды кластера доступны плагину через `share.Runtime`: плагин не импортирует `ungate`.
- Запросы Riak/S3 (`gtgetriakbuckets`, `gtgetriakfiles`, `gtgetriakfileinfo`, `gtdownloadriakfile`, удаление файла) не переносятся и отвечают как неизвестный запрос.

## Capabilities

### New Capabilities

- `plugin-params`: описание параметров плагина и инициализация значений по этому описанию
- `admin-gate`: запросы провайдера администрирования без Riak/S3

### Modified Capabilities

## Impact

- Модули: `share`, `ungate`, `plugins/admin_gate_provider`. Папка с суффиксом `_provider`, имя плагина `admin_gate`.
- Конфиг процесса меняется в памяти. Перезапуск возвращает YAML.
- Отдельного списка query в конфиге Go нет: `gtgetconfquery` отдаёт пустой список, `modify` для `dbQuerys` не находит раздел.
- Вне скоупа: Riak/S3, sqlite и TypeORM, запись YAML, шифрование пароля как в Node, команды restart и сброса классов, которых нет у текущего кластера, формы параметров каждого уже существующего плагина сверх базового описания типа.
