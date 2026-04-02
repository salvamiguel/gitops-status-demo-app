FROM golang:tip-alpine3.23 AS builder
ARG VERSION=dev
WORKDIR /app
COPY go.mod ./
COPY main.go ./
COPY static/ ./static/
RUN CGO_ENABLED=0 go build -ldflags="-X main.Version=${VERSION}" -o server .

FROM scratch
COPY --from=builder /app/server /server
COPY --from=builder /app/static /static
EXPOSE 8080
ENTRYPOINT ["/server"]
