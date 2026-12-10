# syntax=docker/dockerfile:1.7

FROM golang:1.27-alpine AS build

WORKDIR /src
ENV CGO_ENABLED=0 GOWORK=off

COPY shared/go/go.mod shared/go/go.sum ./shared/go/
COPY contracts/gen/go/go.mod contracts/gen/go/go.sum ./contracts/gen/go/
COPY proxy/backend/go.mod proxy/backend/go.sum ./proxy/backend/
RUN cd proxy/backend && go mod download

COPY shared/go ./shared/go
COPY contracts/gen/go ./contracts/gen/go
COPY proxy/backend ./proxy/backend
RUN cd proxy/backend && go build -trimpath -ldflags="-s -w" -o /out/proxy ./cmd

FROM alpine:3.21

RUN addgroup -S -g 10001 app \
    && adduser -S -D -H -u 10001 -G app app \
    && apk add --no-cache ca-certificates wget

COPY --from=build /out/proxy /usr/local/bin/proxy

USER app
EXPOSE 5000 5001

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:5000/healthz >/dev/null || exit 1

ENTRYPOINT ["/usr/local/bin/proxy"]
