# s3_storage

- Type: Data
- Folder: `plugins/s3_storage_data`

File storage in S3 only (MinIO client).

Upload: `json` and a file are required. Key is `cv_file_guid` or a new id; prefix is `dirColumn` from `data` or `master`, otherwise `dir`. JSON gets `cv_file_guid` and `upload_file`. If the SQL body is empty, rows `{ck_id, cv_error}` are returned immediately.

Single with `service.cv_action = D` deletes the object.

Download/raw reads the object by `data.cv_file_guid`. A read error returns `jt_message.error`, not an HTTP error.

After the query, if SQL returned `cv_error`, the uploaded object is deleted.

## Parameters

| Key | Type | Required | Default | Description |
| --- | --- | --- | --- | --- |
| `bucket` | string | yes | | Bucket |
| `dirColumn` | string | no | `cv_dir` | Directory field |
| `dir` | string | no | | Default directory |
| `s3Url` | string | yes | | S3 endpoint |
| `keyId` | string | yes | | Access key |
| `secretKey` | password | yes | | Secret key |

## Example

```yaml
plugin:
  data:
  - name: s3
    plugin: s3_storage
    context: essence
    provider: meta
    parameter:
      bucket: files
      s3Url: http://minio:9000
      keyId: minio
      secretKey: minio123
      dir: uploads
```
