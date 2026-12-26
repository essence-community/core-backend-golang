# postgres-account-auth Specification

## Purpose

Сессия шлюза по учётной записи Postgres или Oracle: явный вход, заголовок Authorization и гостевая учётка.

## Requirements

### Requirement: Вход по query

На `action=auth` провайдер SHALL выполнить тело query, подготовленное контекстом, через источник `db.dataSource`. Первая строка с непустым `ck_id` SHALL создать сессию: идентификатор пользователя — `ck_id`, действия — `ca_actions` из поля `json`, публичные данные сессии — поля этого `json`. Пустая выборка или пустой `ck_id` SHALL завершаться отказом 401 и без сессии.

#### Scenario: Успешный вход

- **WHEN** query входа возвращает строку с `ck_id` и `json.ca_actions`
- **THEN** создаётся сессия этого пользователя, и список действий сессии совпадает с `ca_actions`

#### Scenario: Неверные учётные данные

- **WHEN** query входа не возвращает строк или `ck_id` пуст
- **THEN** ответ 401 и сессия не создаётся

#### Scenario: Нет источника

- **WHEN** в параметрах провайдера нет `db.dataSource` или источник не открывается
- **THEN** инициализация провайдера завершается ошибкой

### Requirement: Заголовок Authorization

Если сессии ещё нет, провайдер SHALL принять `Authorization`, схема которого начинается с `Basic` или `Token` без учёта регистра. `Basic` — это логин и пароль после base64, разделённые первым `:`. `Token` — значение после схемы. Поиск SHALL идти через `pkg_json_account.f_get_user`. Успех SHALL создавать такую же сессию, как вход по query.

#### Scenario: Basic

- **WHEN** сессии нет и заголовок `Authorization: Basic` декодируется в логин и пароль существующей учётки
- **THEN** появляется сессия этой учётки

#### Scenario: Token

- **WHEN** сессии нет и заголовок начинается с `Token`, и по этому значению учётка находится
- **THEN** появляется сессия этой учётки

#### Scenario: Сессия уже есть

- **WHEN** сессия запроса уже загружена
- **THEN** заголовок Authorization её не заменяет

### Requirement: Гостевая учётка

Если сессии нет, параметр `guestAccount` не пуст и параметр запроса `connect_guest` равен `true`, провайдер SHALL создать сессию с идентификатором `guestAccount` без проверки пароля.

#### Scenario: Гость разрешён

- **WHEN** сессии нет, `guestAccount` задан и `connect_guest` равен `true`
- **THEN** создаётся сессия с идентификатором `guestAccount`

#### Scenario: Гость не запрошен

- **WHEN** `guestAccount` задан, но `connect_guest` не `true`
- **THEN** гостевая сессия не создаётся

### Requirement: Длительность

Длительность новой сессии SHALL браться из `sessionDuration`. Если параметр пуст, длительность SHALL быть 60 минут.

#### Scenario: Параметр задан

- **WHEN** `sessionDuration` равен `1h` и вход успешен
- **THEN** срок сессии один час от создания

### Requirement: Ветка Oracle

Если тип источника `db.dataSource` равен `oracle`, провайдер SHALL выполнить тело query входа и SHALL NOT применять Basic, Token и гостевую учётку. Первая строка с непустым `ck_id` SHALL создать сессию: идентификатор — `ck_id`, публичные данные — поля этой строки, действия — `ca_actions` строки, если поле есть. Пустая выборка или пустой `ck_id` SHALL дать 401. Действие, отличное от `auth`, SHALL завершаться `UNSUPPORTED_METHOD`. Пустое тело query SHALL завершаться `NOTFOUND_QUERY`.

#### Scenario: Успешный вход

- **WHEN** тип источника `oracle` и query возвращает строку с `ck_id`
- **THEN** создаётся сессия этого `ck_id`, заголовок Authorization не читается

#### Scenario: Basic на Oracle

- **WHEN** тип источника `oracle`, сессии нет и заголовок `Authorization: Basic`
- **THEN** сессия по заголовку не создаётся

#### Scenario: Чужое действие

- **WHEN** тип источника `oracle` и действие не `auth`
- **THEN** ответ `UNSUPPORTED_METHOD`

### Requirement: Прогрев пользователей Oracle

При старте с типом `oracle` провайдер SHALL прочитать `t_user` (`ck_id`, `cv_login`, `cv_name`, `cv_surname`, `cv_patronymic`) и действия `t_user_role` / `t_d_role` / `t_d_role_action` (`ck_d_action` как число) и записать учётки в каталог пользователей провайдера.

#### Scenario: Пользователь в t_user

- **WHEN** провайдер стартует на источнике `oracle` и в `t_user` есть строка, а в ролях есть её `ck_d_action`
- **THEN** каталог провайдера содержит эту учётку и это действие

### Requirement: Кэш Postgres

При старте с источником Postgres провайдер SHALL записать кэш `role_user` и каталог пользователей, включая внешние учётки `t_account_ext`. Для источника Postgres SHALL слушать канал `events` и SHALL перечитать кэш через 5 секунд, если имя таблицы без учёта регистра оканчивается на `t_account`, `t_account_role`, `t_account_info` или `t_role_action`. Остановка SHALL прекратить слушание.

#### Scenario: Роли в кэше

- **WHEN** провайдер стартует на источнике Postgres и у роли есть действия
- **THEN** кэш `role_user` содержит эту роль и её действия

#### Scenario: Сообщение events

- **WHEN** источник Postgres и в канале `events` приходит таблица `t_account`
- **THEN** через 5 секунд кэш ролей и каталог пользователей перечитываются
