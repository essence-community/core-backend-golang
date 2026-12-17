# query-pagination Specification

## Purpose

Оболочка пагинации, фильтра и сортировки вокруг SQL до подстановки макросов.

## Requirements

### Requirement: Оболочка для sql

Для действия `sql` и непустого тела query плагин SHALL заменить тело на выборку с `count(1) over() as jn_total_cnt`, исходным текстом во вложенном запросе с алиасом `t`, условием `where &FILTER`, порядком `order by &SORT`, `offset &OFFSET rows` и `fetch first &FETCH rows only`. Плагин SHALL NOT подставлять значения вместо этих макросов.

#### Scenario: Обычный sql

- **WHEN** действие `sql` и тело query не пустое
- **THEN** тело содержит `jn_total_cnt`, исходный текст внутри подзапроса и макросы `&FILTER`, `&SORT`, `&OFFSET`, `&FETCH`

#### Scenario: Не sql

- **WHEN** действие не `sql`
- **THEN** тело query не меняется

#### Scenario: Пустое тело

- **WHEN** действие `sql` и тело query пустое
- **THEN** тело остаётся пустым
