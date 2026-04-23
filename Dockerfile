FROM golang:1.26 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/migrate ./cmd/migrate


FROM alpine:3.20 AS api

WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/api /app/api

EXPOSE 8080

CMD ["/app/api"]


FROM alpine:3.20 AS migrate

WORKDIR /app
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/migrate /app/migrate

ENTRYPOINT ["/app/migrate"]
