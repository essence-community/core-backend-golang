# Design

## Context

См. proposal.md. Контекст интеграции кладёт в query обход родителей или, для `auth` из снимка, `cc_request`. Провайдер Node сам читает цепочку и выполняет шаги. Тип источника уже есть у `db.Connection.GetType()`.

## Goals / Non-Goals

**Goals:**

- Один Provider. Ветка SQL только для обхода, если тело query его не содержит.
- Поведение шага как у `CorePGIntegration` и `CoreOracleIntegration`.

**Non-Goals:**

- Второй модуль.
- Общий HTTP-клиент в `share`.

## Decisions

1. Конструктор берёт `db.dataSource` через `GetDataSourceManager`. Нет ключа, источник не открылся или тип не `PostgresType` и не `OracleType` — ошибка.
2. Цепочка хранится по `RequestID` до `ProcessSingle` или `ProcessStream`. Если metadata `interface` есть и тело не обход, цепочка — эта строка: так контекст отдаёт `auth` из снимка.
3. Первая строка SQL решает судьбу шага. Непустой `result` разбирается как JSON. Поток без `result` уходит клиенту целиком, включая первую строку.
4. Для stream транзакцию открывает провайдер: шлюз делает `StartTx` только для single и upload. Ошибка шага откатывает соединение.
5. Внешний вызов — `net/http`. `timeout` — миллисекунды, как в Node. Прокси — URL или JSON Node.
6. Скрипты миграции ищут имя плагина без учёта регистра, затем без `-` и `_`. `CorePGIntegration`, `CoreOracleIntegration` и имена пакетов становятся `integration`.

## Risks / Trade-offs

- [Пустое тело внешнего ответа в Node не завершает promise] → Go кладёт пустой `json_response` и продолжает цепочку.
- [Цепочка в памяти до конца запроса] → запись снимается в `Process`. Повторный `Process` без `InitContext` даёт `NOTFOUND_QUERY`.

## Migration Plan

Плагин молчит без записи в `plugin.provider`. Старые имена переводят скрипты. Откат — убрать запись и вернуть прежний `plugin`.

## Open Questions

Нет.
