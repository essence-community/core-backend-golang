# admin-gate Specification

## Purpose

Отдавать UI админки списки, формы настроек, запись конфигурации и команды сброса через провайдер шлюза, без отдельного хранилища свойств.

## Requirements

### Requirement: Запрос

Провайдер `admin_gate` SHALL обслуживать известное имя запроса AdminGate. Неизвестное имя и запросы Riak/S3 SHALL завершиться ошибкой отсутствующего запроса. `gtgetboolean` SHALL вернуть две записи с `ck_id` истина и ложь.

#### Scenario: Чужой запрос

- **WHEN** пришло имя, которого нет среди запросов провайдера
- **THEN** ответ — ошибка отсутствующего запроса

#### Scenario: Riak

- **WHEN** пришёл запрос `gtgetriakfiles`
- **THEN** ответ — ошибка отсутствующего запроса

### Requirement: Списки конфига

`gtgetconfigs`, `gtgetconfproviders`, `gtgetconfplugins`, `gtgetevent` и `gtgetschedulers` SHALL вернуть записи соответствующего списка глобального конфига. `gtgetservers` SHALL вернуть `cluster.servers` и запись этого узла. `gtgetconfquery` SHALL вернуть пустой список. `gtgetinitedproviders` SHALL вернуть `ck_id` провайдеров и запись `all`. Пароль в `cv_params` SHALL быть скрыт. Список SHALL учитывать сортировку и фильтр из `json`.

#### Scenario: Провайдеры

- **WHEN** в конфиге есть провайдер и пришёл `gtgetconfproviders`
- **THEN** в ответе есть его `ck_id` и имя плагина

#### Scenario: Запросы

- **WHEN** пришёл `gtgetconfquery`
- **THEN** список пуст

### Requirement: Классы

`gtgetpluginsclass`, `gtgetprovidersclass`, `gtgetconfigclass`, `gtgetschedulerclass` и `gtgeteventclass` SHALL вернуть `ck_id` загруженных классов соответствующего типа.

#### Scenario: Классы провайдеров

- **WHEN** загружен класс провайдера и пришёл `gtgetprovidersclass`
- **THEN** ответ содержит `ck_id` этого класса

### Requirement: Пользователи и сессии

`gtgetusers` SHALL вернуть пользователей хранилища контекста запроса: `ck_id`, провайдер, логин и поля данных. `gtgetsessions` SHALL вернуть не больше 20 сессий контекстов конфига. Оба списка SHALL учитывать сортировку и фильтр из `json`.

#### Scenario: Пользователь

- **WHEN** в хранилище контекста есть пользователь и пришёл `gtgetusers`
- **THEN** ответ содержит его `ck_id` и логин

### Requirement: Форма настроек

`gtgetprovidersetting`, `gtgetcontextsetting`, `gtgetpluginsetting`, `gtgetschedulersetting` и `gtgeteventsetting` SHALL вернуть форму `FORM_NESTED` по описанию параметров класса из `json.master.ck_id`. Нет `json` SHALL дать ошибку разбора. Пустой `master.ck_id` SHALL вернуть пустой список. Текущие значения SHALL взяться из записи конфига, нет записи SHALL взять значения по умолчанию. Пароль SHALL отдаться маской, если значение уже есть.

#### Scenario: Форма провайдера

- **WHEN** пришёл `gtgetprovidersetting` с классом провайдера и именем записи
- **THEN** ответ содержит вложенную форму с полями описания этого класса

### Requirement: Запись

`modify` SHALL разобрать `json` и для `dbContexts`, `dbProviders`, `dbPlugins`, `dbEvents`, `dbSchedulers` и `dbServers` выполнить `i`, `u` или `d` в соответствующем списке глобального конфига. `dbQuerys` и неизвестный раздел SHALL завершиться ошибкой разбора. Вставка SHALL добавить запись, правка SHALL обновить её, удаление SHALL убрать её. Нет записи при правке SHALL вернуть ошибку `519`. Маска пароля SHALL оставить прежнее значение. Успех SHALL вернуть `ck_id` и пустой `cv_error`.

#### Scenario: Провайдер добавлен

- **WHEN** `modify` для `dbProviders` с действием `i` и новым `ck_id`
- **THEN** следующая выборка провайдеров содержит эту запись

#### Scenario: Запись пропала

- **WHEN** `modify` с действием `u` для `ck_id`, которого нет
- **THEN** ответ содержит ошибку `519`

### Requirement: Сброс

`gtresetprovider`, `gtresetallprovider`, `gtresetconfig`, `gtresetallconfig` и `gtresetdefaultconfig` SHALL выполнить соответствующую команду на этом узле и отправить её остальным узлам кластера. `gtresetprovider` SHALL снять указанный провайдер. `gtresetconfig` и `gtresetdefaultconfig` SHALL повторно инициализировать указанный контекст. Команды перезапуска, сброса классов и scheduler SHALL завершиться ошибкой. Успех SHALL вернуть `ck_id` и пустой `cv_error`.

#### Scenario: Сброс провайдера

- **WHEN** пришёл `gtresetprovider` с именем поднятого провайдера
- **THEN** экземпляр снят и ответ без ошибки

#### Scenario: Перезапуск

- **WHEN** пришёл `gtrestartgate`
- **THEN** ответ — ошибка, процесс не перезапускается
