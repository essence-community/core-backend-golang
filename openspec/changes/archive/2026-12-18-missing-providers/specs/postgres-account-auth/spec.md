# Spec Delta

## ADDED Requirements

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
