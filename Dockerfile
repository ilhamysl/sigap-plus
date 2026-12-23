FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/go-srikandi ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache poppler-utils tzdata ca-certificates
WORKDIR /app
COPY --from=build /out/go-srikandi /app/go-srikandi
EXPOSE 8080
ENTRYPOINT ["/app/go-srikandi"]
