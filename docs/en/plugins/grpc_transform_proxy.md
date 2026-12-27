# grpc_transform_proxy

- Type: Provider
- Folder: `plugins/grpc_transform_proxy_provider`

gRPC proxy. `Init` requires `host` and `port`; `typeCredentials: ssl` also requires `privateKey` and `certChain`. `proto` is text or a file path; package, services, and methods are read from it.

The query body is a JS expression with fields `package`, `service`, `method`, `args`, `resultParse`, `checkServerIdentity`. An unknown method is error 101. If `args.path` is set, the file is read into `args.content`.

The current implementation does not open a gRPC channel: `invoke` returns `grpc ... no channel host:port`. Proto parsing, certificate check, and result transform run before that.

## Parameters

| Key | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `host` | string | yes | | Host |
| `port` | string | yes | | Port |
| `typeCredentials` | string | no | | Credential type; `ssl` enables key checks |
| `privateKey` | password | no | | Private key |
| `certChain` | long_string | no | | Certificate chain |
| `proto` | long_string | no | | Proto text or file path |
| `cacheClient` | boolean | no | true | Cache the client by `package.service` |
| `timeout` | integer | no | 660 | Timeout in seconds |

## Example

```yaml
plugin:
  provider:
  - name: grpc_api
    plugin: grpc_transform_proxy
    context: essence
    parameter:
      host: 127.0.0.1
      port: "50051"
      proto: /etc/ungate/service.proto
```
