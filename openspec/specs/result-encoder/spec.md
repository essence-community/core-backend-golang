# result-encoder Specification

## Purpose

Перекодировать значение по пути в параметрах между JSON, YAML, XML и BASE64 до вызова провайдера или после него.

## Requirements

### Requirement: Код преобразования

Тип берётся из пути `fvTypeEncodePath`, иначе из `fvTypeEncode`. Плагин SHALL поддержать коды `1` JSON в YAML, `2` YAML в JSON, `3` JSON в XML, `4` XML в JSON, `5` XML в YAML, `6` YAML в XML, `7` кодирование BASE64, `8` декодирование BASE64. Неизвестный код SHALL завершаться ошибкой.

#### Scenario: JSON в YAML

- **WHEN** тип `1` и по `fvPath` лежит JSON-объект
- **THEN** результат — YAML этого объекта

#### Scenario: Неизвестный тип

- **WHEN** тип не из списка `1`–`8`
- **THEN** выполнение завершается ошибкой и провайдер не получает подмену

### Requirement: Момент запуска

При `flBefore` истинном плагин SHALL работать в `BeforeQueryExecutePerform`. При ложном — в `AfterQueryExecutePerform` по строкам результата. Пустой вход или пустой тип SHALL давать ошибку с именами недостающих параметров.

#### Scenario: До провайдера

- **WHEN** `flBefore` истинен и вход найден
- **THEN** тело запроса уходит провайдеру уже с подставленным значением, если `flFinal` ложен

#### Scenario: Нет входа

- **WHEN** по `fvPath` значения нет
- **THEN** ошибка называет параметр `input`

### Requirement: Несколько путей и финальный вывод

Список путей через запятую SHALL читаться слева направо: берётся первое непустое значение. Если тело запроса начинается с `{` или `[`, оно SHALL разбираться как JSON. При `flFinal` истинном результат SHALL записаться по `fvFinalPath`. На действии `file` результат SHALL быть вложением с именем и mime по коду типа.

#### Scenario: Вложение file

- **WHEN** `flFinal` истинен, действие `file` и тип `1`
- **THEN** ответ — файл `output.yaml` с типом `application/x-yaml`
