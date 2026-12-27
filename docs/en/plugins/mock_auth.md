# mock_auth

- Type: AuthProvider
- Folder: `plugins/mock_auth_provider`

Test authentication against a user list in config. Login comes from `cv_login`, password from request parameter `cv_password`. A matching login and password creates a 1-hour session. Otherwise `AUTH_UNAUTHORIZED`.

If password is omitted, the login is used as the password. If `id` is empty, the login is also the identifier. User fields other than `password` go into session data.

`users` may be an array of objects or a JSON string.

## Parameters

| Key | Type | Description |
| --- | --- | --- |
| `users` | repeater | User list |
| `users[].id` | string | Identifier |
| `users[].login` | string | Login |
| `users[].password` | password | Password |
| `users[].actions` | long_string | Action list |

## Example

```yaml
plugin:
  provider:
  - name: mock_auth
    plugin: mock_auth
    context: mock
    parameter:
      users:
      - id: "4fd05ca9-3a9e-4d66-82df-886dfa082113"
        login: admin_core
        password: admin_core
        actions:
        - "491"
        - "492"
```
