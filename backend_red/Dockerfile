FROM golang:1.24-alpine

WORKDIR /app
COPY go.mod .
COPY . .

RUN go build -o backend_red .

EXPOSE 9001

CMD ["./backend_red"]
