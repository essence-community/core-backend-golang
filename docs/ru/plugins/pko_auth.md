# pko_auth

- Тип: AuthProvider
- Папка: `plugins/pko_auth_auth_provider`

Смешанная авторизация: сначала запрос к Postgres, при пустом результате — LDAP. Источник должен быть Postgres. `adUrl` обязателен.

Каталог `s_at.t_account` и действия ролей пишутся в хранилище сессий при `InitSessionStore`.

`ProcessAuth`:

1. Выполняется тело запроса. Строка с `ck_id` открывает сессию по данным БД.
2. Иначе LDAP: пароль, поиск пользователя, сверка серийного номера сертификата с заголовком `forwarded-ssl-client-m-serial`. Пользователь должен быть в каталоге БД. Действия — роли БД, `adDefaultAction` и группы из `adMapGroups`.

`AfterSessionInit` без сессии принимает Basic при непустом `forwarded-ssl-client-m-serial`. Пароль `bogus_auth_gss_passwd` пропускает bind.

`adMapGroups` — строка `группа=действие,действие;группа2=действие`.

## Параметры

| Ключ | Тип | Обязательный | Описание |
| --- | --- | --- | --- |
| `db.dataSource` | string | да | Источник Postgres |
| `adUrl` | string | да | URL LDAP |
| `adLogin` | string | нет | Учётка поиска |
| `adPassword` | password | нет | Пароль поиска |
| `adBaseDN` | string | нет | База поиска |
| `adDefaultAction` | string | нет | Действия через запятую |
| `adMapGroups` | string | нет | Маппинг групп LDAP |
| `sessionDuration` | string | нет | Длительность сессии; по умолчанию 60 минут. Читается кодом, в описании формы нет |

## Пример

```yaml
plugin:
  provider:
  - name: pko
    plugin: pko_auth
    context: essence
    parameter:
      db:
        dataSource: core
      adUrl: ldap://dc.domain.com
      adLogin: CN=svc,DC=domain,DC=com
      adPassword: secret
      adBaseDN: DC=domain,DC=com
      adDefaultAction: "491"
      adMapGroups: "CN=Ops,DC=domain,DC=com=492,493"
```
