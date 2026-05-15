FROM golang:1.25 AS builder

WORKDIR /src

COPY go.mod ./
COPY go.sum* ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/log-parser ./cmd/app

FROM alpine:3.22 AS runtime

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /out/log-parser /app/log-parser

COPY migrations /app/migrations

RUN mkdir -p /app/data

EXPOSE 8080

ENTRYPOINT ["/app/log-parser"]
