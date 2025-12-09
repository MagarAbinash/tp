FROM golang:1.25

RUN go install github.com/air-verse/air@v1.63.0 && \
    go install github.com/go-delve/delve/cmd/dlv@latest

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

CMD ["air"]