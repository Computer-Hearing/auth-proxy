# syntax=docker/dockerfile:1.7

FROM golang:1.27-alpine AS build

WORKDIR /src
ENV CGO_ENABLED=0 GOWORK=off

COPY shared/go/go.mod shared/go/go.sum ./shared/go/
COPY contracts/gen/go/go.mod contracts/gen/go/go.sum ./contracts/gen/go/
COPY auth/backend/go.mod auth/backend/go.sum ./auth/backend/
RUN cd auth/backend && go mod download

COPY shared/go ./shared/go
COPY contracts/gen/go ./contracts/gen/go
COPY auth/backend ./auth/backend
RUN cd auth/backend && go build -trimpath -ldflags="-s -w" -o /out/auth ./cmd

FROM alpine:3.21

RUN addgroup -S -g 10001 app \
    && adduser -S -D -H -u 10001 -G app app \
    && apk add --no-cache ca-certificates wget

COPY --from=build /out/auth /usr/local/bin/auth

USER app
EXPOSE 6000 6001

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:6000/healthz >/dev/null || exit 1

ENTRYPOINT ["/usr/local/bin/auth"]
