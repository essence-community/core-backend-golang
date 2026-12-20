FROM golang:1.27.5-alpine AS build

WORKDIR /src

RUN apk add --no-cache gcc musl-dev git

ENV CGO_ENABLED=1

COPY go.work ./
COPY share/go.mod share/go.sum ./share/
COPY ungate/go.mod ungate/go.sum ./ungate/
COPY plugins/ad_auth_auth_provider/go.mod plugins/ad_auth_auth_provider/go.sum ./plugins/ad_auth_auth_provider/
COPY plugins/admin_gate_provider/go.mod plugins/admin_gate_provider/go.sum ./plugins/admin_gate_provider/
COPY plugins/assets_storage_data/go.mod plugins/assets_storage_data/go.sum ./plugins/assets_storage_data/
COPY plugins/auth_crm_ws_auth_provider/go.mod plugins/auth_crm_ws_auth_provider/go.sum ./plugins/auth_crm_ws_auth_provider/
COPY plugins/check_essence_update_event/go.mod plugins/check_essence_update_event/go.sum ./plugins/check_essence_update_event/
COPY plugins/core_auth_pg_auth_provider/go.mod plugins/core_auth_pg_auth_provider/go.sum ./plugins/core_auth_pg_auth_provider/
COPY plugins/core_localization_event/go.mod plugins/core_localization_event/go.sum ./plugins/core_localization_event/
COPY plugins/core_notification_event/go.mod plugins/core_notification_event/go.sum ./plugins/core_notification_event/
COPY plugins/core_semaphore_event/go.mod plugins/core_semaphore_event/go.sum ./plugins/core_semaphore_event/
COPY plugins/database_provider/go.mod plugins/database_provider/go.sum ./plugins/database_provider/
COPY plugins/encoder_data/go.mod plugins/encoder_data/go.sum ./plugins/encoder_data/
COPY plugins/essence_context/go.mod plugins/essence_context/go.sum ./plugins/essence_context/
COPY plugins/essence_report_integration_data/go.mod plugins/essence_report_integration_data/go.sum ./plugins/essence_report_integration_data/
COPY plugins/extractor_file_to_json_data/go.mod plugins/extractor_file_to_json_data/go.sum ./plugins/extractor_file_to_json_data/
COPY plugins/grid_to_excel_data/go.mod plugins/grid_to_excel_data/go.sum ./plugins/grid_to_excel_data/
COPY plugins/grpc_transform_proxy_provider/go.mod plugins/grpc_transform_proxy_provider/go.sum ./plugins/grpc_transform_proxy_provider/
COPY plugins/integration_context/go.mod plugins/integration_context/go.sum ./plugins/integration_context/
COPY plugins/json_row_column_extractor_data/go.mod plugins/json_row_column_extractor_data/go.sum ./plugins/json_row_column_extractor_data/
COPY plugins/keycloak_auth_auth_provider/go.mod plugins/keycloak_auth_auth_provider/go.sum ./plugins/keycloak_auth_auth_provider/
COPY plugins/mock_auth_provider/go.mod plugins/mock_auth_provider/go.sum ./plugins/mock_auth_provider/
COPY plugins/mock_context/go.mod plugins/mock_context/go.sum ./plugins/mock_context/
COPY plugins/module_storage_data/go.mod plugins/module_storage_data/go.sum ./plugins/module_storage_data/
COPY plugins/opa_render_data/go.mod plugins/opa_render_data/go.sum ./plugins/opa_render_data/
COPY plugins/patcher_data/go.mod plugins/patcher_data/go.sum ./plugins/patcher_data/
COPY plugins/pko_auth_auth_provider/go.mod plugins/pko_auth_auth_provider/go.sum ./plugins/pko_auth_auth_provider/
COPY plugins/pq_default_pagination_data/go.mod plugins/pq_default_pagination_data/go.sum ./plugins/pq_default_pagination_data/
COPY plugins/prepare_query_data/go.mod plugins/prepare_query_data/go.sum ./plugins/prepare_query_data/
COPY plugins/probe_context/go.mod plugins/probe_context/go.sum ./plugins/probe_context/
COPY plugins/proxy_transparent_provider/go.mod plugins/proxy_transparent_provider/go.sum ./plugins/proxy_transparent_provider/
COPY plugins/redis_provider/go.mod plugins/redis_provider/go.sum ./plugins/redis_provider/
COPY plugins/reload_provider_scheduler/go.mod plugins/reload_provider_scheduler/go.sum ./plugins/reload_provider_scheduler/
COPY plugins/rest_essence_proxy_provider/go.mod plugins/rest_essence_proxy_provider/go.sum ./plugins/rest_essence_proxy_provider/
COPY plugins/rest_transform_proxy_provider/go.mod plugins/rest_transform_proxy_provider/go.sum ./plugins/rest_transform_proxy_provider/
COPY plugins/s3_storage_data/go.mod plugins/s3_storage_data/go.sum ./plugins/s3_storage_data/
COPY plugins/token_bearer_auth_auth_provider/go.mod plugins/token_bearer_auth_auth_provider/go.sum ./plugins/token_bearer_auth_auth_provider/
COPY plugins/uspo_integration_data/go.mod plugins/uspo_integration_data/go.sum ./plugins/uspo_integration_data/

RUN go mod download -C share \
  && go mod download -C ungate \
  && for dir in plugins/*/; do go mod download -C "$dir"; done

COPY . .
RUN set -eux; \
  GOWORK=off go generate -C ungate ./constant; \
  mkdir -p /out/plugin; \
  go build -C ungate -o /out/ungate .; \
  for dir in plugins/*/; do \
  name=$(basename "$dir"); \
  go build -C "$dir" -buildmode=plugin -o "/out/plugin/${name}.so" .; \
  done

FROM alpine:3.21

ARG USERGID=1001
ARG GROUPGID=1001

RUN apk add --no-cache curl; \
  adduser -H -D -g ${GROUPGID} -u ${USERGID} ungate

COPY --from=build /usr/lib/libgcc_s.so.1 /usr/lib/libgcc_s.so.1
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build --chown=${USERGID}:${GROUPGID} /out/ungate /usr/local/bin/ungate
COPY --from=build --chown=${USERGID}:${GROUPGID} /out/plugin /usr/local/bin/plugin
COPY example/application.yaml /etc/ungate/application.yaml

ENV UNGATE_CONFIG_PATH=/etc/ungate/application.yaml

USER ${USERGID}

EXPOSE 8080

CMD ["ungate"]
