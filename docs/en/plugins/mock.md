# mock

- Type: Context
- Folder: `plugins/mock_context`

Test context with no class parameters. By query name it returns a fixed response or forwards execution to a provider. `ParamsInfo` is extended with the `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize`, and `lvlLogger` description from the context record.

## Queries

| Name | Behaviour |
| --- | --- |
| `STREAM` | Stream of 10 records with `msg`, `uuid`, `date` |
| `SINGLE` | One record |
| `FILE` | File `example.json` |
| `ERROR` | Gateway error 500 `Test error` |
| `FAULT` | ProcessError 999 `Test error` |
| `DB_SINGLE` | Provider `mock_database`, `select 1, now(), '{}'::jsonb` |
| `DB_STREAM` | Provider `mock_database`, `select * from t_query` |
| `DB_PREPARE_QUERY` | Provider `mock_database`, SQL with macros `&FILTER`, `&SORT`, `&OFFSET`, `&FETCH` |
| `MOCK_AUTH` | Provider `mock_auth` |
| other | Empty result |

Provider names `mock_database` and `mock_auth` are hardcoded. Declare them in `plugin.provider` for the same context.

## Example

```yaml
plugin:
  context:
  - name: mock
    path: /mock
    plugin: mock
    parameter: {}
  provider:
  - name: mock_database
    plugin: database
    context: mock
    parameter:
      db:
        dataSource: core
  - name: mock_auth
    plugin: mock_auth
    context: mock
    parameter:
      users: |
        [{"id":"...","login":"admin_core","actions":[491]}]
```
