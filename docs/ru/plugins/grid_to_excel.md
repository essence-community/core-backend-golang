# grid_to_excel

- Тип: Data
- Папка: `plugins/grid_to_excel_data`

Собирает XLSX из строк результата, если в запросе есть `jsonbc`. Своих параметров нет.

`jsonbc` — JSON:

| Поле | Назначение |
| --- | --- |
| `excelname` | Имя файла без расширения |
| `cv_displayed` | Заголовок и имя листа |
| `columns` | Колонки: `column`, `cv_displayed`, `datatype`, `format`, `decimalprecision`, `currencysign` |

`column` может быть путём через точку. Первая строка — заголовки, дальше данные, автофильтр, ширина 30. Имя файла: параметр `excelname`, иначе `jsonbc.excelname`, иначе `export_excel`. Ответ — файл xlsx.

Пустой `jsonbc`, ошибка JSON или пустой `columns` оставляют исходный результат.

## Пример

```yaml
plugin:
  data:
  - name: excel
    plugin: grid_to_excel
    context: essence
    provider: meta
```
