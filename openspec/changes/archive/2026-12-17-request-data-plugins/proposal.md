# Proposal

## Why

`prepare_query_data` уже подставляет `&FILTER`, `&SORT`, `&OFFSET` и `&FETCH`, но сам SQL этими макросами не оборачивает. В Node это делает `PQAddedDefaultPaginationAndFilter` на `action=sql`. Рядом `JsonRowColumnExtractor` распаковывает JSON-колонку результата в поля строки. Обоих плагинов в Go нет.

## What Changes

- Модуль `plugins/pq_default_pagination_data`: для действия `sql` и непустого тела query обернуть текст так же, как Node: `count(1) over() as jn_total_cnt`, подзапрос, `where &FILTER`, `order by &SORT`, `offset &OFFSET`, `fetch first &FETCH`. Макросы не подставлять — это остаётся `prepare_query`.
- Модуль `plugins/json_row_column_extractor_data`: после выполнения разобрать JSON в названных колонках и слить объект в строку. Массив JSON даёт несколько строк. Битый JSON оставляет строку как есть.
- Оба модуля в `go.work`, экспорт `var Plugin` типа Data.

## Capabilities

### New Capabilities

- `query-pagination`: оболочка пагинации вокруг SQL
- `json-row-extract`: распаковка JSON-колонки результата

### Modified Capabilities

## Impact

- Новые плагины, цепочка data-плагинов в `ungate` уже вызывает `AfterInitQueryPerform` и `AfterQueryExecutePerform`.
- В YAML плагин пагинации должен стоять раньше `prepare_query`, иначе макросы некому подставить.

## Вне скоупа

- Повторный перенос `PrepareQuery`.
- `Encoder`, `GridToExcel`, `ExtractorFileToJson`.
- Интеграции: `S3Storage`, `ModuleStorage`, `AssetsStorage`, `USPOIntegration`, `Patcher`, `OPARender`, `EssenceReportIntegration`.
