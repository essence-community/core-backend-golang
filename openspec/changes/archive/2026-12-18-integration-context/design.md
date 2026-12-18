# Design

## Context

См. proposal.md. Поиск строки, действие, сессия и снимок у Node-контекстов Postgres и Oracle одинаковые. Расходится только тело query. Тип источника уже отдаёт `DataSource.GetType()`: `PostgresType` или `OracleType`.

## Goals / Non-Goals

**Goals:**

- Один Context-плагин. Ветка по типу источника только там, где расходится тело query.
- Снимок `t_interface` в памяти, как у `essence_context`.

**Non-Goals:**

- Второй модуль или общий пакет «на вырост».
- Поле `queryData` в `share/db.Query`.

## Decisions

1. Конструктор берёт `db.dataSource` через `GetDataSourceManager`. Нет ключа, источник не открылся или `GetType()` не `PostgresType` и не `OracleType` — ошибка, плагин не регистрируется. Тип запоминается на экземпляре, повторно источник не опрашивается на каждый запрос.
2. Снимок — `map[string]map[string]any` под `RWMutex`, ключ `strings.ToLower(ck_id)`. `Init` читает `select q.* from t_interface q` и подменяет карту только после успеха. Промах — `select q.* from t_interface q where upper(q.ck_id) = upper(:ck_query)`. `disableCache: true` карту не читает и не пишет. Потолок: один процесс; общий кэш — когда ungate станет несколькими процессами.
3. Строка — в `ResponseMetadata["interface"]`, `ck_id` в нижнем регистре. `cn_action` к строке целого (`int64` или строка цифр), сравнение через `slices.Contains(Session.Action, ...)`. Действие из интерфейса — только если в `Params` нет `action` или текущее действие `auth`.
4. Правила тела одни. Кроме `auth` из снимка пишется обход родителей. Промах и `disableCache` всегда пишут обход, даже для `auth`. Следующий вызов после дописи берёт `cc_request`. Отличается только текст SQL.

Postgres, рекурсивный CTE провайдера Node:

```sql
with recursive ot_interface as (
select
    i.ck_id,
    i.ck_d_interface,
    i.ck_d_provider,
    i.cc_request,
    i.cc_response,
    i.cn_action,
    i.cv_url_request,
    i.cv_url_response,
    i.cv_description,
    1 as lvl,
    i.ck_parent
from
    s_it.t_interface i
where
    upper(i.ck_id) = upper(:ck_query)
union all
select
    i.ck_id,
    i.ck_d_interface,
    i.ck_d_provider,
    i.cc_request,
    i.cc_response,
    i.cn_action,
    i.cv_url_request,
    i.cv_url_response,
    i.cv_description,
    oi.lvl + 1 as lvl,
    i.ck_parent
from
    s_it.t_interface i
join ot_interface oi on
    oi.ck_id = i.ck_parent )
select
    ck_id,
    ck_d_interface,
    ck_d_provider,
    cc_request,
    cc_response,
    cn_action,
    cv_url_request,
    cv_url_response,
    cv_description,
    ck_parent
from
    ot_interface
order by
    lvl desc
```

Oracle:

```sql
select i.*
  from s_it.t_interface i
 start with upper(i.ck_id) = upper(:ck_query)
connect by i.ck_id = prior i.ck_parent
 order by level desc
```
5. `NOTFOUND_QUERY` и `AUTH_DENIED` из `share/error_gate`, в плагине не логировать. Успех — `nil, nil`. `Destroy` источник не закрывает.

## Risks / Trade-offs

- [Пока нет провайдера интеграции, тело обхода выполнит `database`-провайдер] → клиент получит строки `s_it.t_interface`. Откат — не подключать контекст к этому провайдеру.
- [Схема `s_it` в обходе, поиск идёт в `t_interface` без схемы] → так в Node. Менять вместе с провайдером.
- [Два промаха пишут одну карту] → последняя запись по ключу побеждает.

## Migration Plan

Плагин молчит без записи в `plugin.context`. Откат — убрать запись. Отдельные плагины `pg_integration_context` и `oracle_integration_context` не создавать.

## Open Questions

Нет.
