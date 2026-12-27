# essence

- Type: Context
- Folder: `plugins/essence_context`

Essence metamodel context. Queries, pages, and settings are read from the database. The data source is Postgres; Oracle is not selected separately in the current implementation — SQL targets the Core metamodel.

Without `enableCache`, metadata is read on every request. With `enableCache`, the context keeps a snapshot and reloads it on `METARESETCACHE`.

## Parameters

| Key | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `db.dataSource` | string | yes | | Data source name |
| `enableCache` | boolean | no | false | Metadata cache |
| `headerPrefixSetting` | string | no | `ESSENCE-` | Header prefix included in `MTGETSYSSETTINGS` |

The class `ParamsInfo` is extended with the `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize`, and `lvlLogger` description. In YAML they stay on the context record.

## Built-in queries

| Name | Purpose |
| --- | --- |
| `GETMETAMODELPAGE` | Page child objects, `json.filter.ck_page` |
| `GETMETAMODELPAGE2.0` | Full page: `children`, `global_value`, `route` |
| `MTGETPAGEOBJECTS` | Objects by `json.filter.ck_parent` |
| `GETPAGEOBJECT` | Object JSON by `json.filter.ck_page_object` |
| `MODIFY` | Page object modify body |
| `MTGETSYSSETTINGS` | Settings from `t_sys_setting` |
| `METARESETCACHE` | Reload metadata; session required |
| `MODIFYDEFAULTDEPARTMENT` | Session department and time zone |

Other names are looked up in `t_query`. A missing query is an error. A query whose `cr_access` is not `free` requires a session. Action `cn_action` is checked against the session action list.

## Example

```yaml
plugin:
  context:
  - name: essence
    path: /api
    plugin: essence
    sessionStore:
      plugin: database
      db:
        dataSource: core_session
    parameter:
      db:
        dataSource: core
      enableCache: true
```
