FROM golang:1.27.1 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Ключевое: CGO_ENABLED=0 → статический бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/myapp ./cmd

FROM alpine:3.22

RUN apk --no-cache add ca-certificates tzdata

RUN addgroup -S app && adduser -S -G app app

WORKDIR /app
COPY --from=builder /out/myapp /app/myapp
COPY docker/config.json /app/config.json
USER app:app

EXPOSE 8080

CMD ["/app/myapp"]
