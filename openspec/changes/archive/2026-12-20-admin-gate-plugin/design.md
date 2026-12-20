# Design

## Context

См. proposal.md. Node AdminGate — провайдер: `processDml` и `processSql` смотрят `queryName`, списки читают Property, формы зовут `getParamsInfo`, `modify` пишет TypeORM. В Go провайдер видит только `share`, конфиг уже в `share.GetConfig`, кластер и хранилища сессий живут в `ungate`.

## Goals / Non-Goals

**Goals:**

- Провайдер `admin_gate` отвечает на запросы админки без Riak.
- Описание параметров и `InitParams` живут в `share/plugin`.

**Non-Goals:**

- Импорт `ungate` из плагина.
- Отдельная БД свойств и запись YAML.

## Decisions

1. Модуль `plugins/admin_gate_provider`, `var Plugin` с именем `admin_gate`, тип Provider. Заготовка `NewNullInitProviderPlugin`. Образец сборки — соседний provider-модуль.
2. Источник записей — глобальный конфиг. Соответствие разделов Node: `dbContexts` → `plugin.context`, `dbProviders` → `plugin.provider`, `dbPlugins` → `plugin.data`, `dbEvents` → `plugin.event`, `dbSchedulers` → `plugin.scheduler`, `dbServers` → `cluster.servers`. `share.Config.Set` обновляет память процесса. Отдельного списка query нет.
3. `PluginInit` получает метод описания параметров. Нет метода — базовое описание типа: провайдер и auth как `NullProvider`, контекст как основные поля `NullContext`, у data, event и scheduler пустое описание, пока класс своё не задал. `InitParams` повторяет `initParams`: тип, default, обязательность, вложенные поля. Расшифровку пароля Node не переносим: в Go нет того шифра.
4. Форма настроек собирается в плагине по описанию класса и записи конфига. Маска пароля та же строка, что в Node. Поля формы сохраняют имена UI: `ck_page`, `column`, `type`, `childs`, `initvalue`.
5. Списки пользователей и сессий плагин сам не читает: `share.Runtime` получает функции, `ungate` регистрирует обход хранилищ контекста. Рассылка сброса тоже через Runtime: локально плагин вызывает уже существующие сброс провайдера и `Init(true)` контекста, остальные узлы получают команду кластера, если она уже есть.
6. `gtrestartgate`, `gtrestartfullgate`, `gtreloadpluginsclass`, `gtreloadprovidersclass`, `gtreloadconfigclass`, `gtresetscheduler` и `gtresetallscheduler` возвращают ошибку: таких команд у текущего узла нет. Riak-имена дают `NOTFOUND_QUERY`.
7. Сортировка и фильтр списка читают `jl_sort` и фильтр из `json`, как `sortFilesData` и `filterFilesData`. Пустой `json` список не режет.

## Risks / Trade-offs

- [Правка только в памяти] → после рестарта YAML прежний. Откат — перезапуск.
- [Базовое описание вместо полей каждого плагина] → форма показывает общие поля типа, пока класс не отдал своё описание.
- [Пароль без шифра Node] → новое значение пишется как передано, маска не затирает сохранённое.
- [Плагин не видит `ungate`] → без регистрации Runtime списки пользователей и сессий пусты, рассылка не уходит.

## Migration Plan

Плагин молчит, пока его нет в `plugin.provider`. Откат — убрать запись и пересобрать `.so`.

## Open Questions

Нет.
