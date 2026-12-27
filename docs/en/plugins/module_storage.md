# module_storage

- Type: Data
- Folder: `plugins/module_storage_data`

Installs a front-end ZIP module into a directory or S3.

Upload: `json` and a file are required. The archive must contain `config.json` with `name`, `version`, `versionapi`, `manifest`, `files`. The old `/name/version` directory is removed, files from `files` are written, and the original archive is stored as `module.zip`. `data` gets `cv_name`, `cv_version`, `cv_version_api`, `cc_manifest`, `cc_config`.

Single with `service.cv_action = D` deletes `/data.cv_name/data.cv_version`.

## Parameters

| Key | Type | Default | Description |
| --- | --- | --- | --- |
| `typeStorage` | string | `dir` | `dir` or `s3` |
| `path` | string | | Directory root |
| `s3Bucket` | string | | Bucket |
| `s3Url` | string | | S3 endpoint |
| `s3KeyId` | string | | Access key |
| `s3SecretKey` | password | | Secret key |

## Example

```yaml
plugin:
  data:
  - name: modules
    plugin: module_storage
    context: essence
    provider: meta
    parameter:
      typeStorage: dir
      path: /var/lib/ungate/modules
```
