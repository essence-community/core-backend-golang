# patcher

- Type: Data
- Folder: `plugins/patcher_data`

Builds a metadata ZIP patch from the database and stores the archive in S3, or in process memory if `s3Url` is empty.

Parameter `json` is required.

| Condition | Behaviour |
| --- | --- |
| single and `cv_action = D` | Delete object `data.ck_id`, reply `{ck_id}` |
| download/raw and `cv_action = download` | Return the stored ZIP `{id}.zip` |
| download/raw otherwise | Build ZIP, store it, run SQL on the current connection, return the file |

Archive folder and database name by `service.cv_action`:

| Action | Folder | Database |
| --- | --- | --- |
| default | `meta` | `core` |
| `integration` | `integr` | `core_integr` |
| `auth` | `user` | `core_auth` |
| `report` | `report` | `core_report` |

Before SQL, JSON gets `ck_id`, `cv_file_name` (`Patch_YYYYMMDD_HHMMSS.zip`), `cn_size`, and `cv_action` is changed to `I`. A query connection is required. Missing `json` is an error.

## Parameters

| Key | Type | Description |
| --- | --- | --- |
| `s3Url` | string | S3 endpoint; empty means memory |
| `s3Bucket` | string | Bucket |
| `s3KeyId` | string | Access key |
| `s3SecretKey` | password | Secret key |

## Example

```yaml
plugin:
  data:
  - name: patcher
    plugin: patcher
    context: essence
    provider: meta
    parameter:
      s3Url: http://minio:9000
      s3Bucket: patches
      s3KeyId: minio
      s3SecretKey: minio123
```
