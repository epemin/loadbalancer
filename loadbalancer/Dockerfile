FROM golang:1.24-alpine

WORKDIR /app
COPY go.mod .
COPY . .

RUN go build -o loadbalancer .

EXPOSE 8080

CMD ["./loadbalancer"]
