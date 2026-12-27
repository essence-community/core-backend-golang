# assets_storage

- Тип: Data
- Папка: `plugins/assets_storage_data`

Хранит файлы в каталоге или S3. До запроса сохраняет upload и дописывает метаданные в JSON. После запроса download/raw читает файл по ключу. Удаление — `service.cv_action = D` или HTTP `DELETE`.

Каталог: `dirColumn` из входа или `data`, иначе `dirDefault`. Ключ файла: `keyFilePath` (по умолчанию `ck_id`), в том числе путь через точку в строках результата.

`typeStorage: s3` использует MinIO-клиент. Иначе файлы пишутся в `dirPath`.

`finalOut: true` сразу возвращает ключи сохранённых файлов или удаляет файл и отвечает `{ck_id}` без выполнения запроса.

## Параметры

| Ключ | Тип | По умолчанию | Описание |
| --- | --- | --- | --- |
| `typeStorage` | string | `dir` | `dir` или `s3` |
| `dirPath` | string | | Корень каталога |
| `dirColumn` | string | `cv_dir` | Колонка или поля каталога через запятую |
| `dirDefault` | string | | Каталог по умолчанию |
| `s3Bucket` | string | | Корзина |
| `s3Url` | string | | Адрес S3 |
| `s3KeyId` | string | | Access key |
| `s3SecretKey` | password | | Secret key |
| `finalOut` | boolean | false | Ответить без провайдера |
| `keyFilePath` | string | `ck_id` | Путь ключа файла |

## Пример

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
