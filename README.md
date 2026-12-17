# Core Backend Go

Модульная система для создания высокопроизводительных backend приложений на Go с поддержкой плагинов, управления конфигурацией и работы с базами данных.

## 🚀 Основные возможности

-   **Модульная архитектура** с поддержкой плагинов
-   **Универсальная система конфигурации** с поддержкой YAML, JSON, TOML, Properties
-   **Абстракция базы данных** с поддержкой PostgreSQL и Oracle
-   **Система управления сессиями** с поддержкой различных провайдеров аутентификации
-   **Потокобезопасные операции** с использованием RWMutex
-   **Асинхронная обработка** результатов через каналы
-   **Структурированное логирование** с контекстом
-   **HTTP API** с поддержкой JSON/XML ответов

## 📁 Структура проекта

```
core-backend-go/
├── share/                    # Основная библиотека
│   ├── config.go            # Система управления конфигурацией
│   ├── constant.go          # Константы и параметры
│   ├── error.go             # Система обработки ошибок
│   ├── result.go            # Асинхронные результаты
│   ├── session.go           # Управление сессиями
│   ├── logger.go            # Система логирования
│   ├── db/                  # Абстракция базы данных
│   │   ├── db.go           # Основные интерфейсы БД
│   │   ├── query.go        # Структура SQL запросов
│   │   └── postgres.go     # PostgreSQL драйвер
│   └── plugin/             # Система плагинов
│       ├── manager.go      # Менеджер плагинов
│       ├── provider.go     # Интерфейсы провайдеров
│       └── context.go      # Контекст плагинов
├── plugins/                 # Плагины
│   ├── database_provider/  # Провайдер базы данных
│   ├── essence_context/    # Контекст сущностей
│   ├── mock_auth_provider/ # Мок провайдер аутентификации
│   ├── mock_context/       # Мок контекст
│   ├── prepare_query_data/ # Подготовка данных запросов
│   └── probe_context/      # Контекст зондирования
├── ungate/                 # HTTP сервер
│   ├── main.go            # Точка входа
│   ├── http/              # HTTP обработчики
│   │   ├── http.go        # Основной HTTP сервер
│   │   ├── ctrl/          # Контроллеры
│   │   └── session/       # Управление сессиями
│   ├── plugin/            # Плагины сервера
│   └── resource/          # Ресурсы
└── example/               # Примеры использования
    └── application.yaml   # Пример конфигурации
```

## 🛠 Установка и настройка

### Требования

-   Go 1.19+
-   PostgreSQL (опционально)
-   Oracle (опционально)

### Установка

```bash
git clone https://github.com/your-repo/core-backend-go.git
cd core-backend-go
go mod download
```

### Конфигурация

Создайте файл конфигурации `application.yaml`:

```yaml
# Основные настройки сервера
server:
    port: 8080
    host: '0.0.0.0'
    loggerLevel: 'info'

# Источники данных
dataSource:
    - name: 'main_db'
      type: 'postgres'
      host: 'localhost'
      port: 5432
      database: 'myapp'
      username: 'postgres'
      password: 'password'
      disable: false

# Плагины
plugins:
    - name: 'database_provider'
      path: './plugins/database_provider'
      config:
          default_datasource: 'main_db'

    - name: 'essence_context'
      path: './plugins/essence_context'
      config:
          cache_enabled: true
          cache_ttl: 3600

# Настройки сессий
session:
    duration: '1h'
    check_type: 'param_or_cookie'
    secret_key: 'your-secret-key'
```

## 📖 Примеры использования

### Инициализация конфигурации

```go
package main

import (
    "share"
    "log"
)

func main() {
    // Инициализация логгера
    share.InitLogger("MyApp", "1.0.0")

    // Загрузка конфигурации
    config := share.GetConfig()
    config.LoadYaml("application.yaml")
    config.LoadEnv("APP_")

    // Получение значений конфигурации
    port, _ := config.GetInt("server.port")
    dbHost, _ := config.GetString("dataSource.0.host")

    log.Printf("Server will start on port %d", port)
}
```

### Работа с базой данных

```go
package main

import (
    "context"
    "share/db"
    "share"
)

func main() {
    // Получение менеджера источников данных
    manager := db.GetDataSourceManager()

    // Получение источника данных
    ds, err := manager.GetDataSource("main_db")
    if err != nil {
        panic(err)
    }

    // Создание запроса
    query := db.NewQuery("SELECT * FROM users WHERE id = $1")
    query.SetInput(map[string]any{"id": 1})

    // Выполнение запроса
    ctx := context.Background()
    result, err := ds.HandleSingleWithQuery(ctx, query, db.NewOptionHandler())
    if err != nil {
        panic(err)
    }

    // Обработка результата
    if found, ok := result["found"].(bool); ok && found {
        user := result["user"].(map[string]any)
        log.Printf("User: %s", user["name"])
    }
}
```

### Создание плагина

```go
package main

import (
    "share/plugin"
)

type MyPlugin struct {
    config *share.Config
}

func (p *MyPlugin) Initialize(config *share.Config) error {
    p.config = config
    return nil
}

func (p *MyPlugin) Execute(ctx *plugin.Context) (*share.Result, error) {
    // Логика плагина
    return share.NewSingleResultWithCodeAndData(share.Success, "Plugin executed"), nil
}

func (p *MyPlugin) Cleanup() error {
    return nil
}

// Экспорт плагина
func NewPlugin() plugin.Provider {
    return &MyPlugin{}
}
```

### HTTP API

```go
package main

import (
    "net/http"
    "share"
)

func main() {
    // Создание HTTP сервера
    server := &http.Server{
        Addr: ":8080",
        Handler: createHandler(),
    }

    // Запуск сервера
    log.Fatal(server.ListenAndServe())
}

func createHandler() http.Handler {
    mux := http.NewServeMux()

    // Обработчик API
    mux.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
        // Получение сессии
        session := getSession(r)

        // Выполнение запроса к БД
        result := executeQuery("SELECT * FROM users")

        // Отправка JSON ответа
        w.Header().Set("Content-Type", share.JSON_CONTENT_TYPE)
        json.NewEncoder(w).Encode(result)
    })

    return mux
}
```

## 🔧 Система плагинов

### Типы плагинов

1. **Database Provider** - провайдеры баз данных
2. **Auth Provider** - провайдеры аутентификации
3. **Context Provider** - провайдеры контекста
4. **Query Processor** - обработчики запросов

### Структура плагина

```go
type PluginProvider interface {
    Initialize(config *share.Config) error
    Execute(ctx *plugin.Context) (*share.Result, error)
    Cleanup() error
}
```

### Загрузка плагинов

```go
// Создание менеджера плагинов
manager := plugin.NewManager()

// Загрузка плагина
err := manager.LoadPlugin("my_plugin", "./plugins/my_plugin.so")
if err != nil {
    log.Printf("Failed to load plugin: %v", err)
}

// Выполнение плагина
ctx := plugin.NewContext()
result, err := manager.ExecutePlugin("my_plugin", ctx)
```

## 🗄 Система управления конфигурацией

### Поддерживаемые форматы

-   **YAML** (.yaml, .yml)
-   **JSON** (.json)
-   **TOML** (.toml)
-   **Properties** (.properties)
-   **Environment Variables**

### Примеры конфигурации

```yaml
# YAML конфигурация
database:
    host: localhost
    port: 5432
    credentials:
        username: admin
        password: secret

app:
    debug: true
    features:
        - caching
        - logging
        - metrics
```

```json
{
    "database": {
        "host": "localhost",
        "port": 5432
    },
    "app": {
        "debug": true
    }
}
```

```toml
[database]
host = "localhost"
port = 5432

[app]
debug = true
```

### Программное использование

```go
config := share.GetConfig()

// Загрузка из файлов
config.LoadYaml("config.yaml")
config.LoadJSON("config.json")

// Загрузка переменных окружения
config.LoadEnv("APP_")

// Установка значений
config.Set("database.host", "localhost")
config.Set("app.debug", true)

// Получение значений
host, _ := config.GetString("database.host")
debug, _ := config.GetBool("app.debug")
port, _ := config.GetInt("database.port")

// Работа с вложенными конфигурациями
dbConfig, _ := config.GetConfig("database")
dbHost, _ := dbConfig.GetString("host")
```

## 🔐 Система управления сессиями

### Типы проверки сессий

-   **ParamType** - только по параметру запроса
-   **CookieType** - только по cookie
-   **ParamAndCookieType** - по параметру И cookie
-   **ParamOrCookieType** - по параметру ИЛИ cookie

### Примеры использования

```go
// Создание новой сессии
session := share.NewSession()
session.Login = "user123"
session.Provider = "database"
session.Data["role"] = "admin"

// Создание cookie
cookie := &http.Cookie{
    Name: "session",
    Path: "/",
}
sessionCookie := session.CreateCookie(cookie, secretKey)

// Проверка сессии
if session.IsNew {
    // Новая сессия
    session.Expire = time.Now().Add(session.Duration)
}
```

## 📊 Система логирования

### Конфигурация логгера

```go
share.InitLogger("MyApp", "1.0.0")

zap.L().Info("User logged in", zap.String("user", "admin"))
zap.L().Error("Database connection failed", zap.Error(err))
zap.L().Debug("Configuration loaded", zap.Any("config", config))
```

### Уровни логирования

Ключ `server.loggerLevel`: `trace`, `debug`, `info`, `warn`, `error`.

## 🚀 Запуск приложения

### Основной сервер

```bash
cd ungate
go run main.go
```

### С кастомной конфигурацией

```bash
APP_CONFIG_PATH=/path/to/config.yaml go run main.go
```

### В Docker

```dockerfile
FROM golang:1.19-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o main ./ungate

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/main .
COPY --from=builder /app/example/application.yaml .
CMD ["./main"]
```

## 🤝 Вклад в проект

1. Fork репозитория
2. Создайте ветку для новой функции (`git checkout -b feature/amazing-feature`)
3. Зафиксируйте изменения (`git commit -m 'Add amazing feature'`)
4. Отправьте в ветку (`git push origin feature/amazing-feature`)
5. Откройте Pull Request

## 📄 Лицензия

Этот проект лицензирован под MIT License - см. файл [LICENSE](LICENSE) для деталей.

## 🆘 Поддержка

Если у вас есть вопросы или проблемы:

1. Создайте Issue в GitHub
2. Обратитесь к документации в папке `docs/`
3. Проверьте примеры в папке `example/`

## 🔄 Версионирование

Проект использует [SemVer](http://semver.org/) для версионирования. Доступные версии см. в [тегах этого репозитория](https://github.com/your-repo/core-backend-go/tags).
