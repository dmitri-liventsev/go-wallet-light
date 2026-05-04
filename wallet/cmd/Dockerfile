FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV GOFLAGS="-buildvcs=false"

RUN go build -o /wallet ./wallet/cmd;

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*

COPY --from=builder /wallet /wallet

EXPOSE 8080

CMD ["/wallet"]