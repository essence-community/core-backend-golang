# core_auth

- Type: AuthProvider
- Folder: `plugins/core_auth_provider`

Core authentication. The data source type selects the implementation: Postgres or Oracle. One class replaces the former `CoreAuthPG` and `CoreAuthOracle`.

`ProcessAuth` runs the query body and opens a session from the user row. Failure is `AUTH_UNAUTHORIZED`.

## Postgres

When the session store is attached, the user cache and `role_user` map are reloaded. The plugin listens on channel `events` and reloads the cache after 5 seconds if `t_account`, `t_account_role`, `t_account_info`, or `t_role_action` changed.

`AfterSessionInit` without a session:

- `Authorization: Basic` — login and password via `pkg_json_account.f_get_user`
- `Authorization: Token` — login by token
- `guestAccount` and parameter `connect_guest` — guest session

The provider also runs regular single/stream SQL, like `database`.

## Oracle

`InitContext` accepts only `auth` with a non-empty body. The user and action catalog is loaded into the session store. Basic, Token, and guest are not handled.

## Parameters

| Key | Type | Required | Description |
| --- | --- | --- | --- |
| `db.dataSource` | string | yes | Postgres or Oracle source |
| `sessionDuration` | string | no | Session lifetime; default 60 minutes |
| `guestAccount` | string | no | Guest identifier, Postgres only |

## Example

```yaml
plugin:
  provider:
  - name: core_auth
    plugin: core_auth
    context: essence
    parameter:
      db:
        dataSource: core
      sessionDuration: 60m
```
