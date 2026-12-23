FROM golang:1.26.6-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /playloop .

# the binary is static and has the web files inside, so there is nothing else in the image
FROM scratch

COPY --from=builder /playloop /playloop

USER 65534:65534

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=4s --start-period=5s CMD ["/playloop", "healthcheck"]

ENTRYPOINT ["/playloop"]
