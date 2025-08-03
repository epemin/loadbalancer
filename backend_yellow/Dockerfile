FROM golang:1.24-alpine

WORKDIR /app
COPY go.mod .
COPY . .

RUN go build -o backend_yellow .

EXPOSE 9002

CMD ["./backend_yellow"]
