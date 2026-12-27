# opa_render

- Тип: Data
- Папка: `plugins/opa_render_data`

Вызывает внешний бинарник OPA: `opa eval -i input.json -d policy.rego`, при наличии data ещё `-d data.json`, запрос политики через stdin.

`before: true` — оценка до запроса; иначе после, по строкам `jt_result`. Политика, input, data и query читаются из входных параметров по путям. Если `final` ложен и оценка была до запроса, JSON результата пишется в `jt_rego_result`. Иначе результат OPA становится ответом: массив, объект или `{opa: значение}`.

Нет политики или input — ошибка `-1`. `path` должен указывать на исполняемый `opa`.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `path` | string | | Путь к бинарнику OPA |
| `before` | boolean | false | Оценивать до запроса |
| `final` | boolean | true | Вернуть результат клиенту |
| `politicPath` | string | `fvPolitic` | Путь к тексту политики |
| `inputPath` | string | `fvInput` | Путь к input |
| `dataPath` | string | `fvData` | Путь к data |
| `queryPath` | string | `fvQuery` | Путь к запросу Rego |
| `resultPath` | string | `result.*.bindings` | Путь в ответе `opa eval` |
| `dataDefault` | string | | Data по умолчанию |
| `queryDefault` | string | `result := data` | Запрос по умолчанию |

## Пример

```yaml
plugin:
  data:
  - name: opa
    plugin: opa_render
    context: essence
    provider: meta
    parameter:
      path: /usr/local/bin/opa
      before: false
      final: true
```
