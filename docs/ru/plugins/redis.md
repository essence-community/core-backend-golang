# redis

- Тип: Provider
- Папка: `plugins/redis_provider`

Выполняет команду Redis. Тело запроса — JS-выражение (`share/script`). Результат выражения — объект:

| Поле | Назначение |
| --- | --- |
| `command` | Команда Redis |
| `args` | Аргументы |
| `resultPath` | Путь внутри ответа, части через точку |
| `resultParse` | JS по `rows` |
| `resultRowParse` | JS по каждой строке, доступен `row` |

В глобальные переменные выражения попадают входные параметры запроса. Пустая команда — ошибка 400. Если `url` пустой, клиент не создаётся, выполнение вернёт ошибку соединения.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `url` | string | | URL или адрес `host:port`. Формат: `[redis[s]:]//[[user][:password@]][host][:port][/db-number]` |
| `username` | string | | Пользователь, перекрывает URL |
| `password` | password | | Пароль, перекрывает URL |
| `extra` | long_string | `{}` | JSON; поле `db` задаёт номер базы |

## Пример

```yaml
plugin:
  provider:
  - name: cache
    plugin: redis
    context: essence
    parameter:
      url: redis://localhost:6379/0
      extra: '{"db":0}'
```

Пример тела запроса:

```javascript
({ command: "GET", args: [ck_id], resultParse: "rows" })
```
