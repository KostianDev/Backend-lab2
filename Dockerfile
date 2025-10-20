# syntax=docker/dockerfile:1.7

FROM golang:1.25.3-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o expense-app ./src/cmd/app

FROM gcr.io/distroless/base-debian12:nonroot
WORKDIR /home/nonroot

COPY --from=builder /app/expense-app ./expense-app

EXPOSE 8080

ENTRYPOINT ["./expense-app"]
