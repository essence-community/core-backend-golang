# assets_storage

- Type: Data
- Folder: `plugins/assets_storage_data`

Stores files in a directory or S3. Before the query it saves the upload and writes metadata into JSON. After the query, download/raw reads the file by key. Delete is `service.cv_action = D` or HTTP `DELETE`.

Directory: `dirColumn` from input or `data`, otherwise `dirDefault`. File key: `keyFilePath` (default `ck_id`), including a dotted path in result rows.

`typeStorage: s3` uses a MinIO client. Otherwise files are written to `dirPath`.

`finalOut: true` immediately returns saved file keys, or deletes the file and replies `{ck_id}` without running the query.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `typeStorage` | string | `dir` | `dir` or `s3` |
| `dirPath` | string | | Directory root |
| `dirColumn` | string | `cv_dir` | Directory column or fields, comma-separated |
| `dirDefault` | string | | Default directory |
| `s3Bucket` | string | | Bucket |
| `s3Url` | string | | S3 endpoint |
| `s3KeyId` | string | | Access key |
| `s3SecretKey` | password | | Secret key |
| `finalOut` | boolean | false | Reply without the provider |
| `keyFilePath` | string | `ck_id` | File key path |

## Example

```yaml
plugin:
  data:
  - name: assets
    plugin: assets_storage
    context: essence
    provider: meta
    parameter:
      typeStorage: dir
      dirPath: /var/lib/ungate/assets
```
