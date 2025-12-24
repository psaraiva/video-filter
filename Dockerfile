FROM golang:1.25-alpine3.21 AS builder

RUN apk add --no-cache git
WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -o server ./main.go

FROM alpine:3.21
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/extra ./extra
COPY --from=builder /app/public ./public 

ENV PORT=8080
ENV DEBUG=false

EXPOSE 8080
ENTRYPOINT ["./server"]