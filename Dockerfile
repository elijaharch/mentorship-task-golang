FROM golang:1.26.5-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG SERVICE=gateway
RUN CGO_ENABLED=0 go build -trimpath -o /bin/service ./cmd/${SERVICE}

FROM alpine:3.24
COPY --from=builder /bin/service /usr/local/bin/service
USER nobody
ENTRYPOINT ["service"]
