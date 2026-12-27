# crm_ws_auth

- Type: AuthProvider
- Folder: `plugins/crm_ws_auth_provider`

Authentication via CRM SOAP. The user, action, and department catalogs are loaded with `queryMetaUsers`, `queryUsersActions`, and `queryUsersDepartments`. An empty user or action catalog fails session-store init.

`ProcessAuth` calls `queryAuth` with `cv_login`, `cv_password`, `cl_audit`, and `cn_system`. Missing `cn_user` is `AUTH_UNAUTHORIZED`. A SOAP error is `AUTH_CALL_REMOTE`.

Besides auth, these queries are handled:

| Name | Response |
| --- | --- |
| value of `queryGetCrmUrl` | CRM URL from `urlCrmTemplate` and token from `queryToken` |
| `GetUrlForNsi` | NSI link `GetUrlDocReqList` |
| `GetUrlForNsiByTable` | NSI link `GetUrlDocReqCreate` with `nm_table` |

Missing token or URL returns a row with `cv_error: "513"`.

`httpsAgent` is TLS JSON for SOAP and HTTP calls: `rejectUnauthorized: false` disables server certificate verification; `ca`, `cert`, and `key` are a file path or the certificate or key itself.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `urlWSDL` | string | | WSDL URL |
| `nsiGateUrl` | string | | NSI base URL |
| `urlCrmTemplate` | string | | CRM URL template, `{field}` placeholders |
| `sessionDuration` | integer | 60 | Session lifetime in minutes |
| `audit` | string | | `cl_audit` |
| `system` | string | | `cn_system` |
| `queryAuth` | string | | SOAP login query |
| `queryMetaUsers` | string | | User catalog |
| `queryUsersActions` | string | | Actions |
| `queryUsersDepartments` | string | | Departments |
| `queryGetCrmUrl` | string | | CRM URL query name |
| `queryToken` | string | | SOAP token query |
| `httpsAgent` | long_string | | TLS JSON: certificates or `rejectUnauthorized: false` |

## Example

```yaml
plugin:
  provider:
  - name: crm
    plugin: crm_ws_auth
    context: essence
    parameter:
      urlWSDL: http://crm.example/auth?wsdl
      nsiGateUrl: http://nsi.example
      urlCrmTemplate: http://crm.example/open?token={cv_token}
      queryAuth: Auth
      queryMetaUsers: MetaUsers
      queryUsersActions: UserActions
      queryUsersDepartments: UserDepartments
      queryGetCrmUrl: GetCrmUrl
      queryToken: GetToken
```
