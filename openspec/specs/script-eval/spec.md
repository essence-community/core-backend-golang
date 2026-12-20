# script-eval Specification

## Purpose

Вычислять JS-выражение query в процессе шлюза и отдавать значение вызывающему плагину.

## Requirements

### Requirement: Выражение

`share/script` SHALL выполнить текст как `result = (тело)` в QuickJS. Глобальные переменные SHALL быть взяты из карты вызывающего. Неизвестный идентификатор и ошибка синтаксиса SHALL вернуться вызывающему. `undefined` и `null` SHALL дать пустой результат.

#### Scenario: Объект команды

- **WHEN** выражение `({command: "GET", args: [jt_in_param]})` и глобал `jt_in_param` равен `k`
- **THEN** результат содержит `command` `GET` и `args` из одного элемента `k`

#### Scenario: Сломанное выражение

- **WHEN** тело не является допустимым JS
- **THEN** вычисление возвращает ошибку

### Requirement: Движок

Вычисление SHALL идти через `github.com/go-quickjs/go-quickjs`. Сборка плагина SHALL NOT требовать C-библиотеку QuickJS.

#### Scenario: Плагин с выражением

- **WHEN** собирается `.so` плагина, который вызывает `share/script`
- **THEN** линковка не зависит от `libquickjs`
