# extractor_file_to_json

- Тип: Data
- Папка: `plugins/extractor_file_to_json_data`

Разбирает загруженный CSV, XLSX или DBF и кладёт строки в JSON запроса. Работает до выполнения запроса.

Нужен параметр `json`. Для upload без файла — ошибка `тело файла не найдено`. Поддерживаются `.csv`, `.xlsx`, `.dbf`. Иной тип — ошибка неизвестного типа файла.

CSV: колонки `A`, `B`, `C`… по номеру. Строки режутся пачками `rowSize`. В `data[имя поля]` добавляется объект `cv_file_guid`, `cv_file_mime`, `cv_file_name`, `page` (`sheet_index`, `extract_rows`, `num_pack`). Если `cv_file_guid` пуст, генерируется идентификатор. Файл сохраняется в памяти плагина.

Для single: `service.cv_action = D` удаляет сохранённый файл; иначе тело ранее загруженного файла снова разбирается и пишется в `json`.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `csvDelimiter` | string | `;` | Разделитель CSV |
| `rowSize` | integer | 500000 | Размер пачки строк |

## Пример

```yaml
plugin:
  data:
  - name: file_json
    plugin: extractor_file_to_json
    context: essence
    provider: meta
    parameter:
      csvDelimiter: ";"
      rowSize: 10000
```
