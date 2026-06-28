FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/main-app ./cmd/main-app
RUN CGO_ENABLED=0 go build -o /out/process-a ./cmd/process-a
RUN CGO_ENABLED=0 go build -o /out/process-b ./cmd/process-b
RUN CGO_ENABLED=0 go build -o /out/cli ./cmd/cli

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/* /app/
