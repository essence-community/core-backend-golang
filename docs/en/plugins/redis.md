# redis

- Type: Provider
- Folder: `plugins/redis_provider`

Runs a Redis command. The query body is a JS expression (`share/script`). The expression result is an object:

| Field | Purpose |
| --- | --- |
| `command` | Redis command |
| `args` | Arguments |
| `resultPath` | Path inside the reply, parts separated by dots |
| `resultParse` | JS over `rows` |
| `resultRowParse` | JS over each row; `row` is available |

Query input parameters become expression globals. An empty command is error 400. If `url` is empty, no client is created and execution returns a connection error.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `url` | string | | URL or `host:port`. Format: `[redis[s]:]//[[user][:password@]][host][:port][/db-number]` |
| `username` | string | | User, overrides the URL |
| `password` | password | | Password, overrides the URL |
| `extra` | long_string | `{}` | JSON; field `db` sets the database number |

## Example

```yaml
plugin:
  provider:
  - name: cache
    plugin: redis
    context: essence
    parameter:
      url: redis://localhost:6379/0
      extra: '{"db":0}'
```

Example query body:

```javascript
({ command: "GET", args: [ck_id], resultParse: "rows" })
```
