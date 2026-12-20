FROM golang:1.27.5-alpine AS build

WORKDIR /src

RUN apk add --no-cache gcc musl-dev git

ENV CGO_ENABLED=1

COPY go.work ./
COPY share/go.mod share/go.sum ./share/
COPY ungate/go.mod ungate/go.sum ./ungate/
COPY plugins ./plugins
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
