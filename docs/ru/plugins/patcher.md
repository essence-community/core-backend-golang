# patcher

- Тип: Data
- Папка: `plugins/patcher_data`

Собирает ZIP-патч метаданных из БД и хранит архив в S3 или в памяти процесса, если `s3Url` пуст.

Нужен параметр `json`.

| Условие | Поведение |
| --- | --- |
| single и `cv_action = D` | Удалить объект `data.ck_id`, ответ `{ck_id}` |
| download/raw и `cv_action = download` | Отдать сохранённый ZIP `{id}.zip` |
| download/raw иначе | Собрать ZIP, сохранить, выполнить SQL текущего соединения, вернуть файл |

Каталог внутри архива и имя БД по `service.cv_action`:

| Действие | Папка | БД |
| --- | --- | --- |
| по умолчанию | `meta` | `core` |
| `integration` | `integr` | `core_integr` |
| `auth` | `user` | `core_auth` |
| `report` | `report` | `core_report` |

Перед SQL в JSON пишутся `ck_id`, `cv_file_name` (`Patch_YYYYMMDD_HHMMSS.zip`), `cn_size`, `cv_action` меняется на `I`. Нужно соединение query. Нет `json` — ошибка.

## Параметры

| Ключ | Тип | Описание |
| --- | --- | --- |
| `s3Url` | string | Адрес S3; пусто — память |
| `s3Bucket` | string | Корзина |
| `s3KeyId` | string | Access key |
| `s3SecretKey` | password | Secret key |

## Пример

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
