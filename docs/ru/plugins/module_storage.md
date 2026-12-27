# module_storage

- Тип: Data
- Папка: `plugins/module_storage_data`

Устанавливает ZIP-модуль фронта в каталог или S3.

Upload: нужен `json` и файл. В архиве обязателен `config.json` с `name`, `version`, `versionapi`, `manifest`, `files`. Старый каталог `/name/version` удаляется, файлы из `files` записываются, исходный архив кладётся как `module.zip`. В `data` пишутся `cv_name`, `cv_version`, `cv_version_api`, `cc_manifest`, `cc_config`.

Single с `service.cv_action = D` удаляет `/data.cv_name/data.cv_version`.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `typeStorage` | string | `dir` | `dir` или `s3` |
| `path` | string | | Корень каталога |
| `s3Bucket` | string | | Корзина |
| `s3Url` | string | | Адрес S3 |
| `s3KeyId` | string | | Access key |
| `s3SecretKey` | password | | Secret key |

## Пример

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
