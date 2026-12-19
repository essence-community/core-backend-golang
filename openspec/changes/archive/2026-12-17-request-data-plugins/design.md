# Design

## Context

См. proposal.md. `DataPlugin.AfterInitQueryPerform` и `AfterQueryExecutePerform` уже вызываются по списку `plugin.data`. `prepare_query_data` заменяет `&FILTER`, `&SORT`, `&OFFSET`, `&FETCH` в теле. Node-плагин пагинации только оборачивает текст и оставляет макросы. Распаковщик JSON смотрит первую подходящую колонку и дальше все строки тем же правилом.

## Goals / Non-Goals

**Goals:**

- Два маленьких data-плагина с тем же поведением на этих крючках.

**Non-Goals:**

- Менять порядок вызова в `ungate` или подстановку макросов в `prepare_query`.

## Decisions

1. `plugins/pq_default_pagination_data` и `plugins/json_row_column_extractor_data`, оба `NewNullInitDataPlugin`, оба в `go.work`. Имена плагина: `pq_default_pagination` и `json_row_column_extractor` — их пишут в поле `plugin` YAML.
2. Пагинация в `AfterInitQueryPerform`. Действие смотреть как `plugin.StreamAction` (строки `sql` / `stream`). Оболочка — дословный шаблон из Node, исходное тело на месте `$1`. Макросы не трогать.
3. В конфиге запись пагинации стоит раньше `prepare_query`. Иначе `prepare_query` не увидит макросы. Это порядок YAML, не код.
4. Распаковка в `AfterQueryExecutePerform`. Код `Success` и `Error` обрабатываются, `Break` возвращается как есть. Строки читать из канала и собрать новый результат, иначе канал останется пустым для HTTP.
5. Имя колонки фиксируется по первой строке, где оно есть, и применяется к следующим. Это поведение Node (`columnExtract` запоминается). Список `columns` режется по запятой, пробелы по краям снимаются.
6. `extractSingleColumn` по умолчанию false, если ключа нет.

## Risks / Trade-offs

- [Порядок плагинов легко перепутать] → в комментарии к примеру YAML в задаче на проверку, не в рантайме.
- [Слияние ключей JSON затирает поля строки] → как в Node: поля объекта поверх копии строки, исходная колонка удалена.

## Migration Plan

Плагины молчат, пока не добавлены в `plugin.data`. Откат — убрать записи.

## Open Questions

Нет.
