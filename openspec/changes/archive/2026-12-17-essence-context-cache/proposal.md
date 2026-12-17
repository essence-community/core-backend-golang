# Proposal

## Why

При `enableCache` плагин `essence_context` отвечает пустым результатом и не читает метаданные. В Node `CorePGContext` без `disableCache` на старте снимает страницы, query, modify и права в память, а результат query с `cr_cache` `all` или `back` отдаёт повторно без похода в провайдер.

## What Changes

- Модуль `plugins/essence_context`: при `enableCache` `Init` загружает снимок через уже существующие SQL `*_SQL_ALL` в `share/db`.
- `ContextCachePlugin` встраивает `ContextOnlinePlugin`. `enableCache` выбирает его. Проверки доступа остаются в online.
- Те же имена query, что обслуживает online (`GETMETAMODELPAGE`, `GETMETAMODELPAGE2.0`, `MODIFY` и обычный query), читаются из снимка.
- Записи нет в снимке — вызывается тот же online-метод. Найденная строка до ответа записывается в снимок. Следующий запрос с тем же идентификатором в базу за ней не ходит.
- Если у query `cr_cache` равен `all` или `back`, строки ответа запоминаются по ключу из `cv_cache_key_param`. Повтор с тем же ключом возвращает эти строки и не вызывает провайдер. Ключ ставится и когда строка query только что пришла из online.
- `Init(reload=true)` перечитывает снимок и сбрасывает запомненные результаты.

## Capabilities

### New Capabilities

- `essence-context-cache`: снимок метаданных essence и повтор результата query

### Modified Capabilities

## Impact

- `plugins/essence_context` (`pg/cache.go` встраивает online; `pg/online.go` отдаёт сырую страницу через `loadPage`, проверка доступа та же).
- Конфиг `enableCache` уже выбирает cache-плагин в `lib.go`. Новых ключей нет.
- Снимок живёт в памяти процесса. SQLite и TypeORM не добавлять.

## Вне скоупа

- Online-режим и правка его проверок доступа.
- Query, которых нет в текущем `InitContext` Go: sys settings, `metaReset`, department, `GETPAGEOBJECT`.
- Контексты интеграции и Oracle.
- Кластерная рассылка перезагрузки, как `Mask` в Node.
