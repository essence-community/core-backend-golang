# ad-auth Specification

## Purpose

Сессия шлюза по LDAP: пароль, группы как действия и Basic, в том числе пароль nginx GSS.

## Requirements

### Requirement: Вход по паролю

На `action=auth` провайдер SHALL выполнить bind в LDAP логином `cv_login` и паролем `cv_password`. Успех SHALL создать сессию: идентификатор — `ck_id` учётки из каталога пользователей провайдера, иначе `objectSID`. Публичные поля сессии SHALL собираться по `adMapUserAttr` (`inKey` LDAP → `outKey` сессии). Список действий SHALL быть действиями групп из `adMapGroups`, в которых состоит учётка. Ошибка bind или отсутствие учётки SHALL дать 401 без сессии.

#### Scenario: Успешный bind

- **WHEN** `cv_login` и `cv_password` проходят bind и учётка есть в каталоге провайдера
- **THEN** создаётся сессия с `ck_id` этой учётки и действиями её групп

#### Scenario: Неверный пароль

- **WHEN** bind отклоняет логин или пароль
- **THEN** ответ 401 и сессия не создаётся

### Requirement: Заголовок Basic

Если сессии нет и действие не `auth`, провайдер SHALL принять `Authorization`, схема которого начинается с `Basic`. Пароль `bogus_auth_gss_passwd` SHALL пропустить bind. Иной пароль SHALL пройти bind. Учётка SHALL быть найдена в каталоге провайдера. Неуспех SHALL оставить запрос без сессии этого провайдера.

#### Scenario: Пароль nginx GSS

- **WHEN** сессии нет, действие не `auth` и Basic декодируется в логин и пароль `bogus_auth_gss_passwd`, и логин есть в каталоге
- **THEN** создаётся сессия этой учётки без bind

#### Scenario: Обычный Basic

- **WHEN** сессии нет и Basic проходит bind существующей учётки
- **THEN** создаётся сессия этой учётки

### Requirement: Только auth

Действие, отличное от `auth`, SHALL завершаться `UNSUPPORTED_METHOD`. Пустое тело query на `auth` SHALL завершаться `NOTFOUND_QUERY`.

#### Scenario: Чужое действие

- **WHEN** действие запроса `sql`
- **THEN** ответ `UNSUPPORTED_METHOD` и LDAP не вызывается

### Requirement: Каталог при старте

При старте провайдер SHALL записать в каталог пользователей каждую учётку групп из `adMapGroups`: `ck_id` — `objectSID`, поля — по `adMapUserAttr`, действия — по группам. Без `adUrl`, `adLogin` или `adPassword` старт SHALL завершиться ошибкой.

#### Scenario: Группа с пользователями

- **WHEN** провайдер стартует и LDAP отдаёт пользователей группы из `adMapGroups`
- **THEN** эти пользователи читаются из каталога провайдера с действиями группы
