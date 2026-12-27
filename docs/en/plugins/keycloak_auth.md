# keycloak_auth

- Type: AuthProvider
- Folder: `plugins/keycloak_auth_auth_provider`

Keycloak authentication. `isTokenBearer` enables the former `TokenBearerAuth` mode: Bearer token only, no authorization code. `Init` requires `realmUrl`; bearer mode also requires `redirectUrl` or `redirectUri`.

Credentials are read from the top level or from `grantManagerConfig`. Signature check: `publicKey`, otherwise JWKS at `certsUrl` or `{realm}/protocol/openid-connect/certs`. `isIgnoreCheckSignature` disables the check. Extra realms go in `grantManagerConfigs`; selection uses claim `realm` or `iss`.

## Modes

Without `isTokenBearer`:

- a code in parameter `keyCloakParamName` (default `jt_keycloak`) is exchanged for tokens
- login and password use grant `password`
- otherwise redirect to Keycloak

With `isTokenBearer`:

- a request without a session when a session is required is `REQUIRED_AUTH`
- a non-auth action is `UNSUPPORTED_METHOD`
- the session is opened from a Bearer JWT

`AfterSessionInit` refreshes tokens if `needRefreshToken` is true (default true outside bearer). Parameter `adminPathParam` starts the admin callback.

Token roles map to actions through `mapKeyCloakGrant` and `mapKeyCloakGrantRole`. Userinfo fields map through `mapKeyCloakUserInfo`.

`httpsAgent` is TLS JSON for realm requests: `rejectUnauthorized: false` disables server certificate verification; `ca`, `cert`, and `key` are a file path or the certificate or key itself.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `realmUrl` | string | | Realm URL |
| `clientId` | string | | Client ID |
| `secret` | password | | Client secret |
| `redirectUri`, `redirectUrl` | string | | Redirect URI |
| `idKey` | string | `sub` | User id claim |
| `keyCloakParamName` | string | `jt_keycloak` | Front-end code parameter name |
| `isSaveToken` | boolean | | Save the token |
| `isEnableRecursiveAuth` | boolean | | Recursive authentication |
| `disableRecursiveAuth` | boolean | | Inverse of recursive authentication |
| `isTokenBearer` | boolean | | Bearer-only mode |
| `needRefreshToken` | boolean | true | Refresh the token |
| `adminPathParam` | string | `jv_keycloak_path_callback` | Admin callback parameter |
| `httpsAgent` | long_string | | TLS JSON: certificates or `rejectUnauthorized: false` |
| `grantManagerConfig` | nested | | URL, client, secret, proxy, certs, publicKey, ignore signature |
| `grantManagerConfigs` | repeater | | Extra realms |
| `mapKeyCloakGrant` | repeater | | `role` → `action` |
| `mapKeyCloakGrantRole` | repeater | | `grant` → `role` |
| `mapKeyCloakUserInfo` | repeater | | `inKey` → `outKey` |
| `sessionDuration` | string | 60m | Session lifetime. Read by code, not listed on the form |

## Example

```yaml
plugin:
  provider:
  - name: kc
    plugin: keycloak_auth
    context: essence
    parameter:
      realmUrl: https://sso.example/realms/core
      clientId: ungate
      secret: secret
      redirectUrl: https://app.example/callback
      isTokenBearer: false
      mapKeyCloakGrant:
      - role: essence-user
        action: "491"
```
