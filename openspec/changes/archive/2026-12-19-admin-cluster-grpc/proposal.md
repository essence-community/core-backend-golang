# Proposal

## Why

В Go-шлюзе нет admin-кластера из `server/src/admin`: узлы не видят друг друга, команда сброса и запись сессии остаются внутри одного процесса. Node держит сетку WebSocket и msgpack; для Go этот канал заменяется на gRPC Pull/Push.

## What Changes

- Модуль `ungate` поднимает gRPC-сервер кластера с mTLS и к каждому другому узлу открывает потоки Pull и Push по схеме `callback.proto`: клиент шлёт `NotifyRequest` в Push и получает `PongResponse`, в Pull шлёт `PingRequest` и получает `NotifyResponse`.
- Список узлов берётся из конфига и из Kubernetes. Свой узел в исходящие соединения не попадает. Обрыв повторяет подключение через 15 секунд.
- Принятая команда исполняется в том же процессе `ungate`: сброс провайдера и контекста, оповещение, маска, запись сессии, пользователя и кэша, обновление списка узлов.
- Kubernetes, если заданы host и port API, записывает свой pod и соседние pod с теми же labels и переподключает кластер. Нет host — остаётся список из конфига.
- Отдельный процесс admin, WebSocket `adminevents`, msgpack и локальный sqlite свойств не переносятся. **BREAKING** для Node-узлов: они этот gRPC не понимают.

## Capabilities

### New Capabilities

- `admin-cluster`: сетка gRPC между узлами, mTLS, Pull/Push, повтор подключения
- `kube-discovery`: свой pod и соседи по labels Kubernetes обновляют список узлов
- `cluster-command`: узел исполняет команду, пришедшую по кластеру

### Modified Capabilities

## Impact

- Модуль `ungate`: слушатель gRPC, клиент к соседям, обработчики команд, опрос Kubernetes. Зависимости `google.golang.org/grpc` и protobuf только у `ungate`.
- `share` не получает клиент кластера. Плагины кластер не вызывают.
- Конфиг: `cluster.enable`, имя узла, порт gRPC, сертификаты, список соседей. Переменные Kubernetes читаются как в Node.
- Предположение: сессии database уже общие через `share/db`; запись `saveSessCtl` нужна хранилищу в памяти и повторной записи в общее. Конфиг плагинов остаётся YAML, удалённая сущность свойства не пишется в sqlite.
- Вне скоупа: HTTP admin gate, отдельный master-процесс, совместимость с WebSocket Node, sqlite и TypeORM, рассылка `addUser` сверх команд, которые уже есть у HTTP-узла.
