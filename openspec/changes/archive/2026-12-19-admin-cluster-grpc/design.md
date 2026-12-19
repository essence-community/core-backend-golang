# Design

## Context

См. proposal.md. Node поднимает admin отдельным процессом: HTTPS, WebSocket `adminevents`, msgpack, клиент к каждому соседу из `t_servers`. HTTP-узел получает `callProcess` и исполняет команды `ProcessController`. В Go процессы master, http, events, schedulers и admin уже один `ungate`. Локального sqlite нет: конфиг — YAML, сессии database — `share/db`.

## Goals / Non-Goals

**Goals:**

- Сетка gRPC внутри `ungate`, схема потоков как у `callback.proto`.
- Команда соседа исполняется тем же процессом, без IPC.

**Non-Goals:**

- Совместимость с WebSocket Node.
- Отдельный бинарник admin и sqlite свойств.

## Decisions

1. Кластер живёт в `ungate/cluster`, не в плагине. Плагин не импортирует `ungate`, а слушатель и список соседей нужны процессу. `share` кластер не вызывает.
2. Proto повторяет `Callback`: `Push(stream NotifyRequest) returns (stream PongResponse)` и `Pull(stream PingRequest) returns (stream NotifyResponse)`, статусы Success и Error. `query` — имя команды. `PongResponse` дополнительно несёт `data`: иначе `getWsUsers` некуда вернуть список. Статус Queue не используется. Общий `Value` из callback не копируется: `data` — JSON в `bytes`, команды уже JSON.
3. Каждый узел слушает и сам набирает каждого соседа. К соседу открываются оба потока. Исходящий Push доставляет команду соседу и ждёт Pong. Входящий Pull отдаёт команду тому, кто набрал этот узел. Если исходящего Push нет, команда ждёт Pull этого соседа. Два узла могут набрать друг друга: повторная доставка той же команды допустима, обработчики идемпотентны по записи и сбросу.
4. Имя узла — метаданные `node`. mTLS: сервер требует сертификат клиента и проверяет CA, клиент предъявляет сертификат и ключ. Проверку имени хоста не включать: у pod адрес, а не DNS из сертификата, как `checkServerIdentity` в Node.
5. Конфиг: `cluster.enable`, `cluster.node`, `cluster.port`, `cluster.cert`, `cluster.key`, `cluster.ca`, `cluster.servers`. `cluster.enable` ложен, пустой порт или нет файла сертификата — кластер не стартует, HTTP стартует. Kubernetes читает те же env, что Node: `KUBERNETES_SERVICE_HOST`, `KUBERNETES_SERVICE_PORT`, namespace, labels, token, CA. Опрос — `net/http`, без client-go.
6. Список узлов в памяти процесса. Конфиг задаёт начальный список. Kube и `saveServer` его меняют и вызывают дозвон. Свой узел не набирается.
7. Обработчики команд вызывают уже существующие `notify`, маску, `DropProvider` и `Init(true)` поднятого контекста. Для этого `PluginManager` получает сброс всех провайдеров контекста и перезагрузку контекста. Хранилище сессии пишет `ungate/http/session`. SQLite и правка YAML по `savePropertyEntity` не делаются: `t_context` только перезагружает поднятый контекст.
8. Рассылка на все узлы идёт с узла, который команду породил. Отдельного процесса, который пересылает `sendServerAdminCmdAll`, нет.

## Risks / Trade-offs

- [Оба узла набрали друг друга] → команда может прийти и по Push, и по Pull. Обработчики сброса и записи повтор безопасен.
- [Pull без исходящего Push] → команда ждёт, пока сосед откроет Pull. Пока потока нет, рассылка этому соседу не подтверждается.
- [Общий Postgres сессий] → `saveSessCtl` повторно пишет ту же строку. Для хранилища в памяти это единственный способ увидеть чужую сессию.
- [Нет sqlite] → Node-узел после `savePropertyEntity` читал локальную таблицу. Go перезагружает уже поднятый контекст и не меняет файл конфига.

## Migration Plan

Кластер включается `cluster.enable` и сертификатами. Пока флаг ложен или порта нет, поведение HTTP прежнее. Откат — выставить `cluster.enable: false` и перезапустить. Node и Go в одной сетке не соединяются.

## Open Questions

Нет.
