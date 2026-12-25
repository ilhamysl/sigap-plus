# Stage 1: Build Inertia + React + Tailwind v4 frontend assets
FROM node:22-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

# Stage 2: Build Go 1.27 binary
FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/sigap-plus .

# Stage 3: Minimal Alpine runtime
FROM alpine:3.21
RUN apk add --no-cache tzdata ca-certificates
WORKDIR /app
COPY --from=builder /out/sigap-plus /app/sigap-plus
COPY --from=assets /src/public /app/public
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
RUN sed -i 's/\r$//' /app/docker-entrypoint.sh \
    && chmod +x /app/docker-entrypoint.sh \
    && mkdir -p /app/storage/logs /app/storage/framework/cache /app/storage/framework/sessions
EXPOSE 8081
ENTRYPOINT ["/app/docker-entrypoint.sh"]
