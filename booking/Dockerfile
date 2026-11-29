FROM golang:1.27 as builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /out/booking ./cmd/booking


FROM scratch

COPY --from=builder /out/booking /booking

USER 10001:10001

ENTRYPOINT ["/booking"]
