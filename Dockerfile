FROM golang:1.25.5-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/credit-api ./cmd/credit-api
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /credit-api ./cmd/credit-api

FROM scratch

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /credit-api /credit-api

USER 65532:65532
ENV HTTP_ADDR=0.0.0.0:8080

ENTRYPOINT ["/credit-api"]
