# ad_auth

- Type: AuthProvider
- Folder: `plugins/ad_auth_provider`

Authentication via Active Directory / LDAP. `Init` requires `adUrl`, `adLogin`, and `adPassword`. The user catalog is built from members of groups in `adMapGroups` and written to the session store. SID becomes the identifier; actions come from the group map.

`InitContext` accepts only `auth` with a non-empty body. `ProcessAuth` checks login and password by binding as the user and opens a session from the catalog.

`AfterSessionInit` without a session accepts `Authorization: Basic`. Password `bogus_auth_gss_passwd` skips the password check (GSS). The user must be in the group catalog.

## Parameters

| Key | Type | Required | Description |
| --- | --- | --- | --- |
| `adUrl` | string | yes | LDAP URL, for example `ldap://dc.domain.com` |
| `adLogin` | string | yes | Bind account |
| `adPassword` | password | yes | Bind password |
| `adBaseDN` | string | no | Search base |
| `adMapGroups` | repeater | no | `group` → `action` |
| `adMapUserAttr` | repeater | no | Attribute `inKey` → `outKey` |
| `sessionDuration` | string | no | Session lifetime; default 60 minutes. Read by code, not listed on the form |

## Example

```yaml
plugin:
  provider:
  - name: ad
    plugin: ad_auth
    context: essence
    parameter:
      adUrl: ldap://dc.domain.com
      adLogin: CN=svc,DC=domain,DC=com
      adPassword: secret
      adBaseDN: DC=domain,DC=com
      adMapGroups:
      - group: CN=EssenceUsers,DC=domain,DC=com
        action: "491"
```
