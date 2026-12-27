# encoder

- Тип: Data
- Папка: `plugins/encoder_data`

Конвертирует значение по пути. `before: true` (по умолчанию) — до запроса; иначе после, если `before` ложен.

Контекст преобразования: `jt_inparam`, `jt_query`, `jt_result`. Путь `path` может содержать несколько вариантов через запятую. Тип кодирования — `typeEncode` или значение по `typeEncodePath`.

| Код | Преобразование |
| --- | --- |
| `1` | JSON/объект → YAML |
| `2` | YAML → JSON |
| `3` | JSON/объект → XML |
| `4` | XML → JSON |
| `5` | XML → YAML |
| `6` | YAML → XML |
| `7` | Base64 encode |
| `8` | Base64 decode |

Без `final` результат пишется обратно: `jt_query` заменяет тело, `jt_inparam.*` — входной параметр. С `final` для download отдаётся файл (`output.yaml` / `output.json` / `output.xml` / `output.txt`), иначе значение кладётся по `finalPath`.

Нет входа или типа — ошибка `-1` `Not found require params`.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `typeEncode` | string | | Код преобразования |
| `typeEncodePath` | string | | Путь к коду |
| `path` | string | | Путь к значению |
| `before` | boolean | true | До запроса |
| `final` | boolean | false | Вернуть результат клиенту |
| `finalPath` | string | `jt_return_form_data.output` | Путь в итоговой строке |

## Пример

```yaml
plugin:
  data:
  - name: to_yaml
    plugin: encoder
    context: essence
    provider: meta
    parameter:
      typeEncode: "1"
      path: jt_query
      before: true
```
