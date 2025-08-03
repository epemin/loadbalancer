FROM golang:1.24-alpine

WORKDIR /app
COPY go.mod .
COPY . .

RUN go build -o backend_green .

EXPOSE 9003

CMD ["./backend_green"]
