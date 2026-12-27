# crm_ws_auth

- Тип: AuthProvider
- Папка: `plugins/crm_ws_auth_provider`

Авторизация через SOAP CRM. Каталог пользователей, действий и подразделений читается запросами `queryMetaUsers`, `queryUsersActions`, `queryUsersDepartments`. Пустой каталог пользователей или действий — ошибка инициализации хранилища.

`ProcessAuth` вызывает `queryAuth` с `cv_login`, `cv_password`, `cl_audit` и `cn_system`. Нет `cn_user` — `AUTH_UNAUTHORIZED`. Ошибка SOAP — `AUTH_CALL_REMOTE`.

Помимо auth обрабатываются запросы:

| Имя | Ответ |
| --- | --- |
| значение `queryGetCrmUrl` | URL CRM по шаблону `urlCrmTemplate` и токену `queryToken` |
| `GetUrlForNsi` | Ссылка NSI `GetUrlDocReqList` |
| `GetUrlForNsiByTable` | Ссылка NSI `GetUrlDocReqCreate` с `nm_table` |

Нет токена или URL — строка с `cv_error: "513"`.

`httpsAgent` — JSON TLS для SOAP и HTTP-вызовов: `rejectUnauthorized: false` отключает проверку сертификата сервера; `ca`, `cert` и `key` — путь к файлу или сам сертификат либо ключ.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `urlWSDL` | string | | URL WSDL |
| `nsiGateUrl` | string | | Базовый URL NSI |
| `urlCrmTemplate` | string | | Шаблон URL CRM, плейсхолдеры `{поле}` |
| `sessionDuration` | integer | 60 | Длительность сессии в минутах |
| `audit` | string | | `cl_audit` |
| `system` | string | | `cn_system` |
| `queryAuth` | string | | SOAP-запрос входа |
| `queryMetaUsers` | string | | Каталог пользователей |
| `queryUsersActions` | string | | Действия |
| `queryUsersDepartments` | string | | Подразделения |
| `queryGetCrmUrl` | string | | Имя запроса URL CRM |
| `queryToken` | string | | SOAP-запрос токена |
| `httpsAgent` | long_string | | JSON TLS: сертификаты или `rejectUnauthorized: false` |

## Пример

```yaml
plugin:
  provider:
  - name: crm
    plugin: crm_ws_auth
    context: essence
    parameter:
      urlWSDL: http://crm.example/auth?wsdl
      nsiGateUrl: http://nsi.example
      urlCrmTemplate: http://crm.example/open?token={cv_token}
      queryAuth: Auth
      queryMetaUsers: MetaUsers
      queryUsersActions: UserActions
      queryUsersDepartments: UserDepartments
      queryGetCrmUrl: GetCrmUrl
      queryToken: GetToken
```
