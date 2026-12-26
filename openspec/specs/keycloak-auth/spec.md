# keycloak-auth Specification

## Purpose

Сессия по Keycloak: пароль, Bearer или Basic и обратный вызов логина. Режим token bearer и обновление токена включаются параметрами.

## Requirements

### Requirement: Вход по паролю

На `action=auth` непустые `cv_login` и `cv_password` SHALL обменять пароль на токен у realm. Идентификатор сессии SHALL браться из `idKey` (по умолчанию `sub`). Поля сессии SHALL заполняться по `mapKeyCloakUserInfo`. Действия SHALL добавляться из ролей токена по `mapKeyCloakGrant`. При `isSaveToken` в закрытых данных сессии SHALL лежать access token. Пустой логин или пароль, либо отказ realm, SHALL вернуть `REDIRECT_MESSAGE` на URL входа. При `isTokenBearer` URL входа SHALL быть `redirectUrl`; если параметр запроса `jl_keycloak_use_redirect` равен `1`, ответ SHALL быть HTTP 302 на этот URL.

#### Scenario: Пароль принят

- **WHEN** `cv_login` и `cv_password` непусты и realm выдаёт токен с `sub`
- **THEN** создаётся сессия с этим идентификатором и действиями сопоставленных ролей

#### Scenario: Пароль пуст

- **WHEN** `cv_login` или `cv_password` пуст
- **THEN** ответ — редирект на URL входа, сессия не создаётся

### Requirement: Bearer и Basic

Заголовок `Authorization` со схемой `Bearer` или `Basic` SHALL проверить токен у realm и создать или обновить сессию этого провайдера. Тот же хеш access token SHALL оставить текущую сессию этого провайдера без нового обмена. Сессия другого провайдера SHALL остаться. Без `isTokenBearer` ошибка проверки при сессии этого провайдера SHALL завершить сессию. При `isTokenBearer` ошибка проверки без сессии SHALL дать отказ, а не редирект на логин. Нет сессии, включён повторный вход и имя query — запрос данных сессии: SHALL вернуть редирект на URL входа.

#### Scenario: Bearer без сессии

- **WHEN** сессии нет и `Authorization` начинается с `Bearer`, токен принят realm
- **THEN** создаётся сессия пользователя токена

#### Scenario: Чужая сессия

- **WHEN** сессия принадлежит другому провайдеру и проверка токена падает
- **THEN** эта сессия сохраняется

#### Scenario: Тот же токен

- **WHEN** сессия этого провайдера уже хранит хеш пришедшего access token
- **THEN** сессия не пересоздаётся

### Requirement: Обратный вызов

Без `isTokenBearer` параметр `keyCloakParamName` (по умолчанию `jt_keycloak`) SHALL обменять код на токен и вернуть данные новой сессии как результат запроса. Нет grant SHALL дать редирект на URL входа.

#### Scenario: Код принят

- **WHEN** в параметрах есть `jt_keycloak` и realm выдаёт токен
- **THEN** результат запроса — данные созданной сессии

### Requirement: Протухшие токены

Если `needRefreshToken` не выключен, у сессии этого провайдера сохранены access и refresh и оба истекли, провайдер SHALL завершить сессию и вернуть редирект на URL входа. Истёк только access SHALL обновить токен через refresh. При `isTokenBearer` обновление SHALL быть выключено, пока `needRefreshToken` не задан явно.

#### Scenario: Оба токена истекли

- **WHEN** сессия этого провайдера хранит истёкшие access и refresh
- **THEN** сессия удалена и ответ — редирект на URL входа

### Requirement: Несколько realm

`grantManagerConfigs` SHALL задавать дополнительные realm. Bearer с claim `realm` или `iss`, совпадающим с `realmUrl` такого realm, SHALL проверять токен, запрашивать userinfo и обновлять токен у этого realm. В данных сессии SHALL быть `realm` и `client_id` выбранного realm. Пароль и код авторизации SHALL идти в основной realm.

#### Scenario: Bearer другого realm

- **WHEN** `iss` токена равен `realmUrl` из `grantManagerConfigs`
- **THEN** userinfo запрашивается у этого realm и сессия хранит его `realm` и `client_id`

### Requirement: Нет сессии у защищённого query

Если query требует сессию, а сессии нет, без `isTokenBearer` провайдер SHALL вернуть редирект на URL входа. При `isTokenBearer` SHALL вернуть `REQUIRED_AUTH`. Действие, отличное от `auth`, SHALL завершаться `UNSUPPORTED_METHOD`.

#### Scenario: Защищённый query

- **WHEN** query помечен как требующий сессию и сессии нет
- **THEN** ответ — редирект на URL входа

#### Scenario: Token bearer без сессии

- **WHEN** `isTokenBearer` и query требует сессию, а сессии нет
- **THEN** ответ `REQUIRED_AUTH`
