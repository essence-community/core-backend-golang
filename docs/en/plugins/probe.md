# probe

- Type: Context
- Folder: `plugins/probe_context`

Kubernetes probes: readiness, liveness, startup. The response is plain text. Each list pings the named data sources.

The route is usually `/probe/:path`. The `path` value selects the probe.

| `path` | Success | Failure |
| --- | --- | --- |
| `readiness` | `ready` | 500 `not ready` |
| `liveness` | `alive` | 500 `down` |
| `startup` | `started` | 500 `not start` |
| other | | 404 `Not found probe` |

An empty source list counts as success.

## Parameters

| Key | Type | Description |
| --- | --- | --- |
| `readinessDataSource` | string[] | Sources for readiness |
| `livenessDataSource` | string[] | Sources for liveness |
| `startupDataSource` | string[] | Sources for startup |

The class `ParamsInfo` is extended with the `sessionStore`, `skipAccessLog`, `enableCors`, `cors`, `enableHelmet`, `helmet`, `maxFileSize`, `maxLogParamLen`, `maxPostSize`, and `lvlLogger` description. In YAML they stay on the context record.

## Example

```yaml
plugin:
  context:
  - name: probe
    path: /probe/:path
    plugin: probe
    skipAccessLog: true
    parameter:
      startupDataSource:
      - core
      readinessDataSource:
      - core
      livenessDataSource:
      - core
```
