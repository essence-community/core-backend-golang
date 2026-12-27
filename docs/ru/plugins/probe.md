# probe

- Тип: Context
- Папка: `plugins/probe_context`

Проверки Kubernetes: readiness, liveness, startup. Ответ — текст. Для каждого списка пингуются указанные источники данных.

Маршрут обычно `/probe/:path`. Значение `path` выбирает проверку.

| `path` | Успех | Ошибка |
| --- | --- | --- |
| `readiness` | `ready` | 500 `not ready` |
| `liveness` | `alive` | 500 `down` |
| `startup` | `started` | 500 `not start` |
| иное | | 404 `Not found probe` |

Пустой список источников считается успешным.

## Параметры

| Ключ | Тип | Описание |
| --- | --- | --- |
| `readinessDataSource` | string[] | Источники для readiness |
| `livenessDataSource` | string[] | Источники для liveness |
| `startupDataSource` | string[] | Источники для startup |

`ParamsInfo` класса дополняется описанием `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize` и `lvlLogger`. В YAML они остаются на записи context.

## Пример

```yaml
plugin:
  context:
  - name: probe
    path: /probe/:path
    plugin: probe
    skipAccessLog: true
    parameter:
      startupDataSource:
      - core
      readinessDataSource:
      - core
      livenessDataSource:
      - core
```
