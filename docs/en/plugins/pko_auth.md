# pko_auth

- Type: AuthProvider
- Folder: `plugins/pko_auth_auth_provider`

Mixed authentication: Postgres query first, LDAP if the result is empty. The source must be Postgres. `adUrl` is required.

The `s_at.t_account` catalog and role actions are written to the session store in `InitSessionStore`.

`ProcessAuth`:

1. The query body is executed. A row with `ck_id` opens a session from database data.
2. Otherwise LDAP: password, user lookup, certificate serial compared with header `forwarded-ssl-client-m-serial`. The user must be in the database catalog. Actions are database roles, `adDefaultAction`, and groups from `adMapGroups`.

`AfterSessionInit` without a session accepts Basic when `forwarded-ssl-client-m-serial` is present. Password `bogus_auth_gss_passwd` skips bind.

`adMapGroups` is a string `group=action,action;group2=action`.

## Parameters

| Key | Type | Required | Description |
| --- | --- | --- | --- |
| `db.dataSource` | string | yes | Postgres source |
| `adUrl` | string | yes | LDAP URL |
| `adLogin` | string | no | Search account |
| `adPassword` | password | no | Search password |
| `adBaseDN` | string | no | Search base |
| `adDefaultAction` | string | no | Actions, comma-separated |
| `adMapGroups` | string | no | LDAP group map |
| `sessionDuration` | string | no | Session lifetime; default 60 minutes. Read by code, not listed on the form |

## Example

```yaml
plugin:
  provider:
  - name: pko
    plugin: pko_auth
    context: essence
    parameter:
      db:
        dataSource: core
      adUrl: ldap://dc.domain.com
      adLogin: CN=svc,DC=domain,DC=com
      adPassword: secret
      adBaseDN: DC=domain,DC=com
      adDefaultAction: "491"
      adMapGroups: "CN=Ops,DC=domain,DC=com=492,493"
```
