# token-bearer-auth Specification

## Purpose

Сессия по bearer-токену: пароль и заголовок Authorization. Запрос без сессии получает отказ аутентификации, а не страницу входа Keycloak.

## Requirements

### Requirement: Вход по паролю

На `action=auth` непустые `cv_login` и `cv_password` SHALL обменять пароль на токен. Идентификатор сессии SHALL браться из `idKey` (по умолчанию `sub`). Поля — по `mapKeyCloakUserInfo`, действия — по `mapKeyCloakGrant`. Пустой логин или пароль, либо отказ endpoint, SHALL вернуть редирект на `redirectUrl`. Если параметр запроса `jl_keycloak_use_redirect` равен `1`, ответ SHALL быть HTTP 302 на этот URL. Иначе SHALL быть `REDIRECT_MESSAGE` с этим URL.

#### Scenario: Пароль принят

- **WHEN** логин и пароль непусты и endpoint выдаёт токен
- **THEN** создаётся сессия с идентификатором из `sub` и действиями сопоставленных ролей

#### Scenario: Пустой пароль без флага

- **WHEN** пароль пуст и `jl_keycloak_use_redirect` не `1`
- **THEN** ответ `REDIRECT_MESSAGE` с `redirectUrl`, сессии нет

### Requirement: Заголовок Authorization

`Bearer` или `Basic` SHALL проверить токен и создать сессию, если её нет. Тот же хеш access token SHALL оставить текущую сессию этого провайдера без нового обмена. Сессия другого провайдера SHALL не заменяться. Ошибка проверки без сессии SHALL дать отказ, а не редирект на логин.

#### Scenario: Новый Bearer

- **WHEN** сессии нет и `Authorization` начинается с `Bearer`, токен принят
- **THEN** создаётся сессия пользователя токена

#### Scenario: Тот же токен

- **WHEN** сессия этого провайдера уже хранит хеш пришедшего access token
- **THEN** сессия не пересоздаётся

### Requirement: Защищённый query

Если query требует сессию, а сессии нет, провайдер SHALL вернуть `REQUIRED_AUTH`. Действие, отличное от `auth`, SHALL завершаться `UNSUPPORTED_METHOD`.

#### Scenario: Нет сессии

- **WHEN** query требует сессию и сессии нет
- **THEN** ответ `REQUIRED_AUTH`
