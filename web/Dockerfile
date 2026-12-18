# syntax=docker/dockerfile:1

FROM node:24-bookworm-slim AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
# The client assets, and the server-side rendering bundle that gives search
# engines and link previews the full page.
RUN npm run build:ssr

FROM golang:1.27-bookworm AS binary
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/openlingq .

# yt-dlp needs a JavaScript runtime to read YouTube.
FROM denoland/deno:bin AS deno

FROM debian:bookworm-slim
COPY --from=deno /deno /usr/local/bin/deno
COPY --from=assets /usr/local/bin/node /usr/local/bin/node
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates ffmpeg python3 curl libstdc++6 \
    && curl -fsSL https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp -o /usr/local/bin/yt-dlp \
    && chmod +x /usr/local/bin/yt-dlp \
    && apt-get purge -y curl && apt-get autoremove -y && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=binary /out/openlingq ./openlingq
COPY --from=assets /app/public ./public
COPY --from=assets /app/bootstrap/ssr ./bootstrap/ssr
RUN mkdir -p storage && useradd --system --home /app openlingq && chown -R openlingq storage
USER openlingq

ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000 LOG_CHANNEL=stderr INERTIA_SSR=true
EXPOSE 8000
VOLUME /app/storage

# The guided courses ship in the binary: importing them again only changes what changed.
# The SSR server runs next to the app; if it stops, pages render in the browser.
CMD ["sh", "-c", "./openlingq migrate --force && ./openlingq courses:import && { node bootstrap/ssr/app.js & } && exec ./openlingq"]
