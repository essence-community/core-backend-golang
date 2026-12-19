# core-notification Specification

## Purpose

Доставлять неотправленные оповещения из таблицы уведомлений пользователям, которые держат соединение уведомлений этого провайдера авторизации.

## Requirements

### Requirement: Пробуждение

Плагин SHALL открыть источник `db.dataSource`. Для Postgres SHALL слушать канал `events` и SHALL читать оповещения, когда имя таблицы в сообщении без учёта регистра оканчивается на `t_notification`. Для Oracle SHALL опрашивать `t_notification` и SHALL NOT ждать подписку на изменение таблицы. И Postgres, и Oracle SHALL повторять чтение раз в `timeoutTimer` секунд. Пустой `timeoutTimer` SHALL значить 5. Остановка SHALL прекратить слушание и опрос.

#### Scenario: Сообщение Postgres

- **WHEN** источник Postgres и в канале `events` приходит таблица `t_notification`
- **THEN** плагин читает оповещения, не дожидаясь следующего интервала

#### Scenario: Oracle без подписки

- **WHEN** источник Oracle и в `t_notification` появляется строка
- **THEN** плагин читает её при очередном опросе и не открывает подписку на изменение таблицы

### Requirement: Получатели

Чтение SHALL взять идентификаторы пользователей, у которых открыто соединение уведомлений провайдера `authProvider`. Пустой список SHALL не читать таблицу и SHALL не менять строки.

#### Scenario: Нет соединений

- **WHEN** у провайдера `authProvider` нет открытых соединений уведомлений
- **THEN** таблица оповещений не читается

### Requirement: Разбор сообщения

Для каждой прочитанной строки плагин SHALL разобрать `cv_message` как JSON, если текст начинается с `{`, иначе взять пустой объект. Текст SHALL уйти соединениям пользователя строки и провайдера `authProvider`.

#### Scenario: Текст не JSON

- **WHEN** `cv_message` не начинается с `{`
- **THEN** плагин считает сообщение пустым объектом

### Requirement: Выгрузка и перезагрузка

Непустой `export_excel` SHALL отправить JSON-массив с `event` `export_excel` и `data.url`. Иначе непустой `reloadpageobject` SHALL отправить `event` `reloadpageobject` и эти данные. Другие поля сообщения в этих двух случаях SHALL в ответ не попасть.

#### Scenario: Выгрузка

- **WHEN** в сообщении непустой `export_excel`
- **THEN** пользователь получает `event` `export_excel` и `data.url`, равный этому значению

#### Scenario: Перезагрузка объекта

- **WHEN** `export_excel` пуст и `reloadpageobject` не пуст
- **THEN** пользователь получает `event` `reloadpageobject` и данные этого поля

### Requirement: Обычное оповещение

Если нет `export_excel` и `reloadpageobject`, непустые `cv_error`, `jt_message`, `jt_form_message` либо непустой объект SHALL отправить `event` `notification`. В `data` SHALL быть `ck_id` строки и поля сообщения. Пустой объект без этих полей SHALL клиенту не уходить.

#### Scenario: Обычное сообщение

- **WHEN** `cv_message` — JSON без `export_excel` и `reloadpageobject` и с непустым полем
- **THEN** пользователь получает массив с `event` `notification`, `ck_id` строки и полями сообщения

### Requirement: Статус строки

После успешного разбора и решения об отправке плагин SHALL записать строке `cl_sent` 2. Ошибка разбора SHALL записать `cl_sent` 0 и SHALL NOT отправлять текст. Запись SHALL идти тем же изменением уведомления, что использует источник этого типа.

#### Scenario: Успешная отправка

- **WHEN** сообщение разобрано и текст отправлен либо отправлять было нечего
- **THEN** у строки `cl_sent` равен 2

#### Scenario: Битый JSON

- **WHEN** `cv_message` начинается с `{` и не разбирается как JSON
- **THEN** клиент текст не получает и у строки `cl_sent` равен 0
