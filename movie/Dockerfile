FROM golang:1.27 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /out/movie ./cmd/movie

FROM scratch

COPY --from=builder /out/movie /movie

USER 10001:10001

ENTRYPOINT ["/movie"]
