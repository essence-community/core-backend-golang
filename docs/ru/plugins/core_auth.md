# core_auth

- Тип: AuthProvider
- Папка: `plugins/core_auth_provider`

Авторизация Core. Тип источника выбирает реализацию: Postgres или Oracle. Один класс заменяет бывшие `CoreAuthPG` и `CoreAuthOracle`.

`ProcessAuth` выполняет тело запроса и открывает сессию по строке пользователя. Неуспех — `AUTH_UNAUTHORIZED`.

## Postgres

При привязке хранилища сессий кэш пользователей и карта `role_user` перечитываются. Плагин слушает канал `events` и через 5 секунд перечитывает кэш, если изменились `t_account`, `t_account_role`, `t_account_info` или `t_role_action`.

`AfterSessionInit` без сессии:

- `Authorization: Basic` — вход по логину и паролю через `pkg_json_account.f_get_user`
- `Authorization: Token` — вход по токену
- `guestAccount` и параметр `connect_guest` — гостевая сессия

Провайдер также выполняет обычные single/stream SQL, как `database`.

## Oracle

`InitContext` принимает только `auth` с непустым телом. Каталог пользователей и действий читается в хранилище сессий. Basic, Token и гость не обрабатываются.

## Параметры

| Ключ | Тип | Обязательный | Описание |
| --- | --- | --- | --- |
| `db.dataSource` | string | да | Источник Postgres или Oracle |
| `sessionDuration` | string | нет | Длительность сессии; по умолчанию 60 минут |
| `guestAccount` | string | нет | Идентификатор гостя, только Postgres |

## Пример

```yaml
plugin:
  provider:
  - name: core_auth
    plugin: core_auth
    context: essence
    parameter:
      db:
        dataSource: core
      sessionDuration: 60m
```
