FROM golang:1.27 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/auth ./cmd/auth

FROM scratch

COPY --from=builder /out/auth /auth

USER 10001:10001

EXPOSE 8081

ENTRYPOINT ["/auth"]