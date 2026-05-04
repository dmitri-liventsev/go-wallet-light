FROM golang:1.25

WORKDIR /app

# install air
RUN go install github.com/air-verse/air@latest
RUN go install github.com/onsi/ginkgo/v2/ginkgo@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV GOFLAGS="-buildvcs=false"

EXPOSE 8080

CMD ["air"]