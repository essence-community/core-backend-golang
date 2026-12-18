# pko-auth Specification

## Purpose

Сессия ПКО: сначала строка учётки Postgres, иначе LDAP и сверка серийного номера клиентского сертификата.

## Requirements

### Requirement: Вход по query

На `action=auth` провайдер SHALL выполнить тело query через источник `db.dataSource`. Непустая выборка SHALL создать сессию: идентификатор — `ck_id` первой строки, публичные данные — эта строка. Источник не `postgres` и не `postgresql` SHALL завершать старт ошибкой.

#### Scenario: Строка учётки есть

- **WHEN** query входа возвращает строку с `ck_id`
- **THEN** создаётся сессия этого `ck_id` и LDAP не вызывается

#### Scenario: Нет источника

- **WHEN** в параметрах нет `db.dataSource` или источник не открывается
- **THEN** инициализация провайдера завершается ошибкой

### Requirement: Запасной LDAP

Пустая выборка query SHALL выполнить bind логином `cv_login` и паролем `cv_password`. Сертификат LDAP `userCertificate` SHALL быть PEM, а его серийный номер SHALL совпасть с заголовком `forwarded-ssl-client-m-serial` без учёта регистра. Учётка SHALL уже быть в каталоге провайдера. Иначе ответ SHALL быть 401.

#### Scenario: Сертификат совпал

- **WHEN** query пуст, bind успешен, серийный номер сертификата равен заголовку и логин есть в каталоге
- **THEN** создаётся сессия `ck_id` из каталога, действия дополняются группами `adMapGroups` и `adDefaultAction`

#### Scenario: Серийный номер другой

- **WHEN** query пуст, bind успешен, а серийный номер не равен заголовку
- **THEN** ответ 401 и сессия не создаётся

### Requirement: Basic и сертификат

Если сессии нет, действие не `auth`, есть заголовок `forwarded-ssl-client-m-serial` и `Authorization` начинается с `Basic`, провайдер SHALL принять пароль `bogus_auth_gss_passwd` без bind либо выполнить bind. Дальше SHALL действовать та же сверка сертификата и каталога, что у запасного LDAP.

#### Scenario: GSS и верный сертификат

- **WHEN** сессии нет, Basic содержит пароль `bogus_auth_gss_passwd`, сертификат совпал и логин есть в каталоге
- **THEN** создаётся сессия этой учётки

### Requirement: Каталог при старте

При старте провайдер SHALL прочитать учётки `s_at.t_account` и действия `t_account_role` / `t_role_action` и записать их в каталог пользователей провайдера.

#### Scenario: Учётка в базе

- **WHEN** провайдер стартует и в `s_at.t_account` есть строка
- **THEN** эта учётка читается из каталога провайдера вместе с её `ck_action`

### Requirement: Только auth

Действие, отличное от `auth`, SHALL завершаться `UNSUPPORTED_METHOD`. Пустое тело query SHALL завершаться `NOTFOUND_QUERY`.

#### Scenario: Чужое действие

- **WHEN** действие запроса `sql`
- **THEN** ответ `UNSUPPORTED_METHOD`
