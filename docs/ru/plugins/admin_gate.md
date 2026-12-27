# admin_gate

- Тип: Provider
- Папка: `plugins/admin_gate_provider`

Административный провайдер шлюза. Своих параметров класса нет. Имя запроса сравнивается без учёта регистра. Неизвестное имя — `NOTFOUND_QUERY`.

## Запросы чтения

| Имя | Ответ |
| --- | --- |
| `gtGetBoolean` | `true` / `false` |
| `gtGetUsers` | Пользователи хранилищ контекста |
| `gtGetSessions` | Сессии, не больше 20 строк |
| `gtGetServers` | Список серверов |
| `gtGetConfProviders`, `gtGetConfigs`, `gtGetConfPlugins`, `gtGetEvent`, `gtGetSchedulers` | Записи конфига соответствующего раздела |
| `gtGetInitedProviders` | Имена провайдеров плюс `all` |
| `gtGetPluginsClass`, `gtGetProvidersClass`, `gtGetConfigClass`, `gtGetSchedulerClass`, `gtGetEventClass` | Классы плагинов |
| `gtGetProviderSetting`, `gtGetContextSetting`, `gtGetPluginSetting`, `gtGetSchedulerSetting`, `gtGetEventSetting` | Форма настроек экземпляра. У scheduler в форму входит `shedlock` с записи. У context — `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize` и `lvlLogger` |
| `gtGetConfQuery` | Пустой список |

Списки фильтруются и сортируются параметрами запроса.

## Изменение и сброс

`modify` меняет раздел конфига. Раздел берётся из тела запроса, `queryStr` или параметра `query`: `dbContexts`, `dbProviders`, `dbPlugins`, `dbEvents`, `dbSchedulers`. Действие в `service.cv_action`: вставка, обновление, удаление. `dbQuerys` не поддерживается. Пароли в форме маскируются. У scheduler `cl_enable` и `cv_cron` пишутся ещё как `enable` и `cron`. `shedlock` из формы сохраняется на записи, не в `parameter`. У context `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize` и `lvlLogger` тоже сохраняются на записи.

`gtResetProvider`, `gtResetAllProvider`, `gtResetConfig`, `gtResetAllConfig`, `gtResetDefaultConfig` сбрасывают экземпляры.

`gtRestartGate`, `gtRestartFullGate`, `gtReloadPluginsClass`, `gtReloadProvidersClass`, `gtReloadConfigClass`, `gtResetScheduler`, `gtResetAllScheduler` отвечают `NOT_IMPLEMENTED`.

## Пример

```yaml
plugin:
  provider:
  - name: admin
    plugin: admin_gate
    context: essence
    parameter: {}
```
