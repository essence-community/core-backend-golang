# script-eval Specification

## Purpose

Вычислять JS-выражение query в процессе шлюза и отдавать значение вызывающему плагину.

## Requirements

### Requirement: Выражение

`share/script` SHALL выполнить текст как `result = (тело)` в QuickJS. Перед выражением SHALL быть загружены встроенные `lodash`, `moment`, `QS`, `YAML`, `isEmpty`, `util`, `Buffer` и `UUID` из `share/script/js/libs.js`. `scripts/pack_js.sh` SHALL скачать последние версии этих пакетов и собрать этот файл. Глобальные переменные SHALL быть взяты из карты вызывающего. Неизвестный идентификатор и ошибка синтаксиса SHALL вернуться вызывающему. `undefined` и `null` SHALL дать пустой результат.

#### Scenario: Объект команды

- **WHEN** выражение `({command: "GET", args: [jt_in_param]})` и глобал `jt_in_param` равен `k`
- **THEN** результат содержит `command` `GET` и `args` из одного элемента `k`

#### Scenario: lodash и moment

- **WHEN** выражение вызывает `lodash.add(2, 3)` и `moment("2020-01-02").format("YYYY")`
- **THEN** результат содержит `5` и `2020`

#### Scenario: Сломанное выражение

- **WHEN** тело не является допустимым JS
- **THEN** вычисление возвращает ошибку

### Requirement: Движок

Вычисление SHALL идти через `github.com/go-quickjs/go-quickjs`. Сборка плагина SHALL NOT требовать C-библиотеку QuickJS.

#### Scenario: Плагин с выражением

- **WHEN** собирается `.so` плагина, который вызывает `share/script`
- **THEN** линковка не зависит от `libquickjs`
