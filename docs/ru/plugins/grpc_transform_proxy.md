# grpc_transform_proxy

- Тип: Provider
- Папка: `plugins/grpc_transform_proxy_provider`

Прокси gRPC. `Init` требует `host` и `port`, при `typeCredentials: ssl` — `privateKey` и `certChain`. `proto` — текст или путь к файлу; из него читаются package, сервисы и методы.

Тело запроса — JS-выражение с полями `package`, `service`, `method`, `args`, `resultParse`, `checkServerIdentity`. Неизвестный метод — ошибка 101. Если `args.path` задан, файл читается и кладётся в `args.content`.

Вызов канала в текущей реализации не открывает gRPC-соединение: `invoke` возвращает ошибку `grpc ... no channel host:port`. Разбор proto, проверка сертификата и преобразование результата выполняются до этого.

## Параметры

| Ключ | Тип | Обязательный | По умолчанию | Описание |
| --- | --- | --- | --- | --- |
| `host` | string | да | | Хост |
| `port` | string | да | | Порт |
| `typeCredentials` | string | нет | | Тип учётных данных, `ssl` включает проверку ключей |
| `privateKey` | password | нет | | Закрытый ключ |
| `certChain` | long_string | нет | | Цепочка сертификатов |
| `proto` | long_string | нет | | Proto или путь к файлу |
| `cacheClient` | boolean | нет | true | Кэш клиента по `package.service` |
| `timeout` | integer | нет | 660 | Таймаут в секундах |

## Пример

```yaml
plugin:
  provider:
  - name: grpc_api
    plugin: grpc_transform_proxy
    context: essence
    parameter:
      host: 127.0.0.1
      port: "50051"
      proto: /etc/ungate/service.proto
```
