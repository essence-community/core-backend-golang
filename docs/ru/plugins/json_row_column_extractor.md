# json_row_column_extractor

- Тип: Data
- Папка: `plugins/json_row_column_extractor_data`

Разворачивает JSON из колонки результата в поля строки. Работает в `AfterQueryExecutePerform` для успешного результата и результата с ошибкой шлюза.

Первая подходящая колонка из `columns` выбирается по первой строке. Значение — объект, массив или JSON-строка. Объект сливается в строку, колонка удаляется. Массив объектов даёт несколько строк; остальные поля исходной строки копируются. Не-JSON оставляет строку как есть.

Если `extractSingleColumn` истинен и в строке ровно одна колонка с JSON, разворачивается она.

## Параметры

| Ключ | Тип | Описание |
| --- | --- | --- |
| `columns` | string | Имена колонок через запятую |
| `extractSingleColumn` | boolean | Разворачивать единственную JSON-колонку |

## Пример

```yaml
plugin:
  data:
  - name: json_extract
    plugin: json_row_column_extractor
    context: essence
    provider: meta
    parameter:
      columns: json,cv_payload
      extractSingleColumn: true
```
