# mock_auth

- Тип: AuthProvider
- Папка: `plugins/mock_auth_provider`

Тестовая авторизация по списку пользователей из конфига. Логин берётся из `cv_login`, пароль — из параметра запроса `cv_password`. Совпадение логина и пароля создаёт сессию на 1 час. Иначе `AUTH_UNAUTHORIZED`.

Если пароль не указан, паролем считается логин. Если `id` пуст, идентификатором тоже становится логин. Поля пользователя кроме `password` попадают в данные сессии.

`users` может быть массивом объектов или JSON-строкой.

## Параметры

| Ключ | Тип | Описание |
| --- | --- | --- |
| `users` | repeater | Список пользователей |
| `users[].id` | string | Идентификатор |
| `users[].login` | string | Логин |
| `users[].password` | password | Пароль |
| `users[].actions` | long_string | Список действий |

## Пример

```yaml
plugin:
  provider:
  - name: mock_auth
    plugin: mock_auth
    context: mock
    parameter:
      users:
      - id: "4fd05ca9-3a9e-4d66-82df-886dfa082113"
        login: admin_core
        password: admin_core
        actions:
        - "491"
        - "492"
```
