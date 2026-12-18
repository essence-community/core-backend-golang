# opa-render Specification

## Purpose

Посчитать локальную политику OPA по путям politics, input и data и подставить результат в запрос или в строки ответа.

## Requirements

### Requirement: Локальный eval

Плагин SHALL запускать локальный eval бинарём `fvPath` как `eval -i input.json -d <политика> --stdin`, query уходит в stdin. Политика, input, data и query SHALL браться по путям, иначе из значений по умолчанию. Ответ SHALL разбираться по `fvResultPath` (по умолчанию `result.*.bindings`). При `flBefore` и ложном `flFinal` JSON решения SHALL попасть в `jt_rego_result`. При истинном `flFinal` или после провайдера результат SHALL быть этим решением.

#### Scenario: До провайдера

- **WHEN** `flBefore` истинен, `flFinal` ложен и заданы политика и input
- **THEN** во входе есть `jt_rego_result`, провайдер вызывается

#### Scenario: После провайдера

- **WHEN** `flBefore` ложен и в строке результата есть политика и input
- **THEN** ответ плагина — разобранное решение, а не исходная строка

### Requirement: Нет обязательных данных

Если политика, input или query пусты и значения по умолчанию их не закрывают, плагин SHALL вернуть ошибку и не вызывать eval.

#### Scenario: Нет политики

- **WHEN** путь `fvPoliticPath` ничего не находит и политики по умолчанию нет
- **THEN** выполнение завершается ошибкой и команда не запускается
