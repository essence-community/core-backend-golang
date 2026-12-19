# core-semaphore Specification

## Purpose

Включать и снимать маску технических работ по значению строки семафора `GUI_blocked`, чтобы открытые соединения получили событие маски.

## Requirements

### Requirement: Текущее значение

При старте плагин SHALL прочитать `cn_value` строки `t_semaphore` с `ck_id` `GUI_blocked`. Значение не ноль SHALL включить маску. Ноль SHALL выключить маску. Нет строки SHALL попасть в лог, и чтение SHALL повториться.

#### Scenario: Интерфейс заблокирован

- **WHEN** при старте `GUI_blocked` имеет `cn_value` не ноль
- **THEN** маска включается

#### Scenario: Строки нет

- **WHEN** строки `GUI_blocked` нет
- **THEN** маска этим чтением не меняется и чтение повторяется

### Requirement: Слежение

Для Postgres плагин SHALL слушать канал `events` и SHALL заново выставить маску по `cn_value` из сообщения, когда имя таблицы без учёта регистра оканчивается на `t_semaphore`. Для Oracle плагин SHALL опрашивать `GUI_blocked` раз в 5 секунд и SHALL NOT ждать подписку на изменение таблицы. Остановка SHALL прекратить слушание и опрос.

#### Scenario: Сообщение Postgres

- **WHEN** источник Postgres и сообщение канала называет таблицу `t_semaphore` с `cn_value` 0
- **THEN** маска выключается

#### Scenario: Опрос Oracle

- **WHEN** источник Oracle и `cn_value` строки `GUI_blocked` сменился
- **THEN** не позже чем через 5 секунд маска совпадает с новым значением
