# integration-context Specification

## Purpose

Один контекст интеграции находит интерфейс по имени query, проверяет доступ и готовит тело query по типу источника: Postgres или Oracle.

## Requirements

### Requirement: Поиск интерфейса

Контекст SHALL найти строку `t_interface` по имени query без учёта регистра. В metadata запроса `interface` SHALL лежать эта строка, а `ck_id` SHALL быть в нижнем регистре. Успех SHALL NOT возвращать клиенту готовый результат.

#### Scenario: Строка найдена

- **WHEN** имя query совпадает с `ck_id` в другом регистре
- **THEN** metadata `interface` содержит эту строку с `ck_id` в нижнем регистре, и запрос передаётся провайдеру

#### Scenario: Строки нет

- **WHEN** интерфейса с таким именем нет
- **THEN** контекст возвращает `NOTFOUND_QUERY`, и провайдер не вызывается

#### Scenario: Ошибка источника

- **WHEN** чтение `t_interface` завершается ошибкой источника
- **THEN** вызывающий получает эту ошибку, а не `NOTFOUND_QUERY`

#### Scenario: Несколько строк

- **WHEN** источник вернул несколько строк на одно имя
- **THEN** в metadata попадает первая

### Requirement: Провайдер и действие

`ProviderName` SHALL быть равен `ck_d_provider`. Если параметр `action` не передан или действие `auth`, контекст SHALL выставить действие по `ck_d_interface`: `select` и `streamselect` — `sql`, `dml` и `streamdml` — `dml`, `auth` — `auth`, `file` и `file_download` — `file`, `upload` и `file_upload` — `upload`, любой другой тип — `sql`. Иначе действие запроса SHALL сохраниться.

#### Scenario: Действие не передано

- **WHEN** параметра `action` нет и `ck_d_interface` равен `dml`
- **THEN** действие запроса `dml`, а провайдер равен `ck_d_provider`

#### Scenario: Явное действие

- **WHEN** клиент передал `action` `file`, а интерфейс имеет тип `select`
- **THEN** действие остаётся `file`

#### Scenario: Действие auth заменяется

- **WHEN** клиент передал `action` `auth`, а `ck_d_interface` равен `upload`
- **THEN** действие становится `upload`

#### Scenario: Неизвестный тип интерфейса

- **WHEN** параметра `action` нет и `ck_d_interface` не из списка
- **THEN** действие `sql`

### Requirement: Сессия и доступ

Если `ck_d_interface` не `auth`, контекст SHALL пометить запрос как требующий сессию. Если при этом действие не `auth`, текстовый вид целого `cn_action` SHALL входить в список действий сессии, иначе контекст SHALL вернуть `AUTH_DENIED`. Тип `auth` SHALL NOT требовать сессию и SHALL NOT проверять `cn_action`.

#### Scenario: Действие есть в сессии

- **WHEN** тип `select`, `cn_action` равен 10 и в сессии есть `10`
- **THEN** отказа нет, и запрос помечен как требующий сессию

#### Scenario: Действия нет в сессии

- **WHEN** тип `dml`, сессия есть, а её список действий не содержит `cn_action`
- **THEN** контекст возвращает `AUTH_DENIED`, и провайдер не вызывается

#### Scenario: Сессии нет

- **WHEN** тип `select` и сессии нет
- **THEN** контекст возвращает `AUTH_DENIED`

#### Scenario: Тип auth

- **WHEN** `ck_d_interface` равен `auth` и сессии нет
- **THEN** проверка `cn_action` не выполняется, и сессия не требуется

#### Scenario: Запрос с действием auth

- **WHEN** тип `select`, действие запроса `auth` и сессии нет
- **THEN** проверка `cn_action` пропускается, но запрос остаётся помеченным как требующий сессию

### Requirement: Тело query по типу источника

Кроме попадания в снимок строки `auth`, контекст SHALL записать обход `s_it.t_interface` от `ck_id` вверх по `ck_parent`. Postgres — рекурсивный CTE, порядок по `lvl` DESC. Oracle — `START WITH upper(ck_id) = upper(:ck_query)`, `CONNECT BY ck_id = PRIOR ck_parent`, `ORDER BY level DESC`. Для `auth` из снимка тело SHALL быть `cc_request`.

#### Scenario: Обычный интерфейс из снимка

- **WHEN** снимок содержит интерфейс не типа `auth`
- **THEN** тело query — обход родителей своего типа источника, а не `cc_request`

#### Scenario: Postgres и Oracle обходят одних родителей

- **WHEN** одна и та же цепочка `ck_parent` запрошена на postgres и на oracle
- **THEN** оба тела идут от найденного `ck_id` вверх по `ck_parent`, Postgres через рекурсивный CTE, Oracle через `CONNECT BY`

#### Scenario: Auth из снимка

- **WHEN** снимок содержит интерфейс типа `auth`
- **THEN** тело query равно `cc_request` этой строки

#### Scenario: Auth без снимка

- **WHEN** `disableCache` равен `true` и тип интерфейса `auth`
- **THEN** тело query — обход родителей, а не `cc_request`

#### Scenario: Повтор auth после промаха

- **WHEN** строки `auth` не было в снимке, база её вернула, и то же имя запрашивают снова
- **THEN** первый вызов готовит обход родителей, второй подставляет `cc_request`

### Requirement: Снимок интерфейсов

Пока `disableCache` не равен `true`, `Init` SHALL загрузить строки `t_interface` в память и обслуживать поиск из снимка. Промах SHALL прочитать строку из базы и до ответа дописать её в снимок. `disableCache: true` SHALL читать одну строку на вызов и SHALL NOT брать её из снимка. Ошибка загрузки SHALL завершать `Init` и SHALL NOT подменять прежний снимок пустым. `Init` с перезагрузкой SHALL перечитать снимок.

#### Scenario: Попадание в снимок

- **WHEN** снимок уже содержит этот интерфейс
- **THEN** контекст не выполняет отдельный поиск этой строки в базе

#### Scenario: Промах

- **WHEN** строки нет в снимке, а база её возвращает
- **THEN** ответ готовится по этой строке, и повтор того же имени берётся из снимка

#### Scenario: Кэш выключен

- **WHEN** `disableCache` равен `true` и тот же интерфейс запрашивают дважды
- **THEN** каждый вызов читает строку из базы

#### Scenario: Загрузка снимка не удалась

- **WHEN** источник возвращает ошибку во время загрузки и снимок уже был
- **THEN** `Init` завершается этой ошибкой, а прежний снимок остаётся

#### Scenario: Перезагрузка

- **WHEN** контекст инициализируют повторно с перезагрузкой и загрузка успешна
- **THEN** снимок совпадает с новым чтением базы

### Requirement: Источник

Инициализация SHALL завершаться ошибкой, если нет `db.dataSource`, источник не открывается или его тип не postgres и не oracle.

#### Scenario: Нет источника

- **WHEN** параметра `db.dataSource` нет или источник не открывается
- **THEN** плагин не становится готовым

#### Scenario: Чужой тип

- **WHEN** источник открыт, но его тип не postgres и не oracle
- **THEN** инициализация завершается ошибкой
