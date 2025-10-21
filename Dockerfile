FROM golang:1.25.1 AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app .

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/app .

RUN ls -l /app

ENV PORT=8080
EXPOSE 8080

CMD ["./app"]

