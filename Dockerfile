# syntax=docker/dockerfile:1

# Build the frontend assets into public/build.
FROM node:24-bookworm-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

# Compile the application into one static binary. Migrations and views are
# embedded in it, so only public/ and storage/ need to sit beside it.
FROM golang:1.27-bookworm AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app && adduser -S -G app app
WORKDIR /srv/app

COPY --from=binary /out/app ./app
COPY --from=assets /src/public ./public
COPY --chown=app:app storage ./storage
COPY docker/entrypoint.sh /usr/local/bin/entrypoint
RUN chmod +x /usr/local/bin/entrypoint

ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=7790 \
    LOG_CHANNEL=stderr

USER app
EXPOSE 7790
HEALTHCHECK --interval=30s --timeout=3s --start-period=20s \
    CMD wget -qO- http://127.0.0.1:7790/up >/dev/null || exit 1

ENTRYPOINT ["entrypoint"]
