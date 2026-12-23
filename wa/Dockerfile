FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/wa-gateway . \
 && mkdir -p /out/data

FROM scratch
COPY --from=build /out/wa-gateway /wa-gateway
COPY --from=build --chown=1000:1000 /out/data /data
USER 1000:1000
ENV WA_DATA=/data TMPDIR=/data
ENTRYPOINT ["/wa-gateway"]
