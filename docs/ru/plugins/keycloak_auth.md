# keycloak_auth

- Тип: AuthProvider
- Папка: `plugins/keycloak_auth_auth_provider`

Авторизация Keycloak. `isTokenBearer` включает режим бывшего `TokenBearerAuth`: только Bearer-токен, без кода авторизации. `Init` требует `realmUrl`; в bearer-режиме ещё `redirectUrl` или `redirectUri`.

Учётные данные читаются с верхнего уровня или из `grantManagerConfig`. Проверка подписи: `publicKey`, иначе JWKS по `certsUrl` или `{realm}/protocol/openid-connect/certs`. `isIgnoreCheckSignature` отключает проверку. Несколько realm задаются в `grantManagerConfigs`; выбор по claim `realm` или `iss`.

## Режимы

Без `isTokenBearer`:

- код в параметре `keyCloakParamName` (по умолчанию `jt_keycloak`) обменивается на токены
- логин и пароль — grant `password`
- иначе редирект на Keycloak

С `isTokenBearer`:

- запрос без сессии при необходимости сессии — `REQUIRED_AUTH`
- не-auth действие — `UNSUPPORTED_METHOD`
- сессия открывается по Bearer JWT

`AfterSessionInit` обновляет токены, если `needRefreshToken` (по умолчанию true вне bearer). Параметр `adminPathParam` запускает admin callback.

Роли токена сопоставляются с действиями через `mapKeyCloakGrant` и `mapKeyCloakGrantRole`. Поля userinfo — через `mapKeyCloakUserInfo`.

`httpsAgent` — JSON TLS для запросов к realm: `rejectUnauthorized: false` отключает проверку сертификата сервера; `ca`, `cert` и `key` — путь к файлу или сам сертификат либо ключ.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `realmUrl` | string | | URL realm |
| `clientId` | string | | Client ID |
| `secret` | password | | Secret клиента |
| `redirectUri`, `redirectUrl` | string | | Redirect URI |
| `idKey` | string | `sub` | Claim идентификатора пользователя |
| `keyCloakParamName` | string | `jt_keycloak` | Имя параметра кода на фронте |
| `isSaveToken` | boolean | | Сохранять токен |
| `isEnableRecursiveAuth` | boolean | | Рекурсивная авторизация |
| `disableRecursiveAuth` | boolean | | Инверсия рекурсивной авторизации |
| `isTokenBearer` | boolean | | Режим bearer-only |
| `needRefreshToken` | boolean | true | Обновлять токен |
| `adminPathParam` | string | `jv_keycloak_path_callback` | Параметр admin callback |
| `httpsAgent` | long_string | | JSON TLS: сертификаты или `rejectUnauthorized: false` |
| `grantManagerConfig` | nested | | URL, клиент, secret, proxy, certs, publicKey, ignore signature |
| `grantManagerConfigs` | repeater | | Дополнительные realm |
| `mapKeyCloakGrant` | repeater | | `role` → `action` |
| `mapKeyCloakGrantRole` | repeater | | `grant` → `role` |
| `mapKeyCloakUserInfo` | repeater | | `inKey` → `outKey` |
| `sessionDuration` | string | 60m | Длительность сессии. Читается кодом, в описании формы нет |

## Пример

```yaml
plugin:
  provider:
  - name: kc
    plugin: keycloak_auth
    context: essence
    parameter:
      realmUrl: https://sso.example/realms/core
      clientId: ungate
      secret: secret
      redirectUrl: https://app.example/callback
      isTokenBearer: false
      mapKeyCloakGrant:
      - role: essence-user
        action: "491"
```
