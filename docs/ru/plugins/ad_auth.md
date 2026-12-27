# ad_auth

- Тип: AuthProvider
- Папка: `plugins/ad_auth_provider`

Авторизация через Active Directory / LDAP. `Init` требует `adUrl`, `adLogin` и `adPassword`. Каталог пользователей собирается по членам групп из `adMapGroups` и пишется в хранилище сессий. SID становится идентификатором, действия — из маппинга групп.

`InitContext` принимает только `auth` с непустым телом. `ProcessAuth` проверяет логин и пароль bind-ом пользователя и открывает сессию из каталога.

`AfterSessionInit` без сессии принимает `Authorization: Basic`. Пароль `bogus_auth_gss_passwd` пропускает проверку пароля (GSS). Пользователь должен быть в каталоге групп.

## Параметры

| Ключ | Тип | Обязательный | Описание |
| --- | --- | --- | --- |
| `adUrl` | string | да | URL LDAP, например `ldap://dc.domain.com` |
| `adLogin` | string | да | Учётка bind |
| `adPassword` | password | да | Пароль bind |
| `adBaseDN` | string | нет | База поиска |
| `adMapGroups` | repeater | нет | `group` → `action` |
| `adMapUserAttr` | repeater | нет | `inKey` → `outKey` атрибутов |
| `sessionDuration` | string | нет | Длительность сессии; по умолчанию 60 минут. Читается кодом, в описании формы нет |

## Пример

```yaml
plugin:
  provider:
  - name: ad
    plugin: ad_auth
    context: essence
    parameter:
      adUrl: ldap://dc.domain.com
      adLogin: CN=svc,DC=domain,DC=com
      adPassword: secret
      adBaseDN: DC=domain,DC=com
      adMapGroups:
      - group: CN=EssenceUsers,DC=domain,DC=com
        action: "491"
```
