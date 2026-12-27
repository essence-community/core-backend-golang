# s3_storage

- Тип: Data
- Папка: `plugins/s3_storage_data`

Хранилище файлов только в S3 (клиент MinIO).

Upload: нужен `json` и файл. Ключ — `cv_file_guid` или новый id; префикс — `dirColumn` из `data` или `master`, иначе `dir`. В JSON пишутся `cv_file_guid` и `upload_file`. Если тело SQL пустое, сразу возвращаются строки `{ck_id, cv_error}`.

Single с `service.cv_action = D` удаляет объект.

Download/raw читает объект по `data.cv_file_guid`. Ошибка чтения отдаёт `jt_message.error`, не HTTP-ошибку.

После запроса, если SQL вернул `cv_error`, загруженный объект удаляется.

## Параметры

| Ключ | Тип | Обязательный | По умолчанию | Описание |
| --- | --- | --- | --- | --- |
| `bucket` | string | да | | Корзина |
| `dirColumn` | string | нет | `cv_dir` | Поле каталога |
| `dir` | string | нет | | Каталог по умолчанию |
| `s3Url` | string | да | | Адрес S3 |
| `keyId` | string | да | | Access key |
| `secretKey` | password | да | | Secret key |

## Пример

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
