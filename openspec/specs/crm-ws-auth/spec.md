# crm-ws-auth Specification

## Purpose

Сессия и ссылки CRM/NSI через внешний сервис CRM WS: вход по имени query и три именованных запроса ссылок.

## Requirements

### Requirement: Вход

На `action=auth` провайдер SHALL вызвать query `queryAuth` с параметрами входа, `cl_audit` и `cn_system`. Непустой ответ SHALL создать сессию с идентификатором `cn_user` первой строки. Пустой ответ SHALL дать 401. Ошибка вызова SHALL дать `AUTH_CALL_REMOTE`. Длительность SHALL браться из `sessionDuration` в минутах. Пустой параметр SHALL означать 60 минут.

#### Scenario: Пользователь найден

- **WHEN** `queryAuth` возвращает строку с `cn_user`
- **THEN** создаётся сессия этого `cn_user`

#### Scenario: Сервис недоступен

- **WHEN** вызов `queryAuth` завершается ошибкой сети
- **THEN** ответ `AUTH_CALL_REMOTE` и сессия не создаётся

### Requirement: Каталог при старте

При старте провайдер SHALL загрузить пользователей `queryMetaUsers`, действия из `queryUsersActions` (`cv_actions` через запятую) и департаменты из `queryUsersDepartments` (`cv_departments` через запятую) в каталог пользователей. Пустой список пользователей или действий SHALL остановить старт ошибкой.

#### Scenario: Пользователь и действия

- **WHEN** мета возвращает пользователя, а действия — список `cv_actions` для его `ck_user`
- **THEN** в каталоге у этой учётки те же числовые действия

### Requirement: Ссылка CRM

Имя query, равное `queryGetCrmUrl` без учёта регистра, SHALL запросить токен `queryToken` для `cn_user` сессии и подставить поля ответа в `urlCrmTemplate` (`{имя}`). Пустой токен SHALL вернуть строку с `cv_error` ключа `513` и пустым `ck_id`.

#### Scenario: Токен есть

- **WHEN** имя query совпадает с `queryGetCrmUrl` и `queryToken` вернул поля шаблона
- **THEN** результат содержит `cv_url` после подстановки и `cv_error` пуст

### Requirement: Ссылки NSI

Имя `geturlfornsi` SHALL запросить у шлюза NSI query `GetUrlDocReqList`. Имя `geturlfornsibytable` SHALL запросить `GetUrlDocReqCreate` с `nm_table` из `json.filter.cv_table`. В URL ответа SHALL подставиться `[token]` из `queryToken`. Пустой `nsiGateUrl`, пустой ответ NSI или пустой токен SHALL вернуть строку с `cv_error` ключа `513`. Иное имя query SHALL дать `NOTFOUND_QUERY`.

#### Scenario: Список NSI

- **WHEN** имя query `geturlfornsi`, NSI вернул `nm_url` с `[token]` и CRM вернул `cv_token`
- **THEN** результат содержит `cv_url` с подставленным токеном

#### Scenario: Неизвестное имя

- **WHEN** действие не `auth` и имя query не из трёх известных
- **THEN** ответ `NOTFOUND_QUERY`
