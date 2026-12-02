# syntax=docker/dockerfile:1

FROM --platform=linux/arm64 golang:1.24-bookworm

# Pin Node.js to 22.x from NodeSource and yt-dlp to an exact, known-good release.
# Never use "latest"/--update-to: in June 2026 an unpinned nightly broke search and
# returned 403s. The previous pin (nightly 2026.06.21.235142) stopped working on
# 2026-11-24 when YouTube rolled out a new player (n-challenge solver failure +
# SABR-only mweb/web_embedded formats, zero audio/video formats). Bumped to the
# stable 2026.11.23 release, verified: audio m4a + 1080p video downloads OK.
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl gnupg && \
    mkdir -p /etc/apt/keyrings && \
    curl -fsSL https://deb.nodesource.com/gpgkey/nodesource-repo.gpg.key | gpg --dearmor -o /etc/apt/keyrings/nodesource.gpg && \
    echo "deb [signed-by=/etc/apt/keyrings/nodesource.gpg] https://deb.nodesource.com/node_22.x nodistro main" > /etc/apt/sources.list.d/nodesource.list && \
    apt-get update && apt-get install -y --no-install-recommends \
    nodejs ffmpeg mpv pulseaudio-utils python3 python3-venv curl apt-utils chromium && \
    curl -fsSL https://github.com/yt-dlp/yt-dlp/releases/download/2026.11.23/yt-dlp -o /usr/local/bin/yt-dlp && \
    chmod +x /usr/local/bin/yt-dlp && \
    # Ensure node is discoverable by yt-dlp (some distros only provide nodejs).
    if [ -x /usr/bin/nodejs ] && [ ! -x /usr/bin/node ]; then ln -s /usr/bin/nodejs /usr/bin/node; fi && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Cache Go modules separately from source to avoid re-downloading on code changes.
COPY go.mod go.sum ./
RUN go mod download

# Chromecast helper (jobs with output: chromecast): pychromecast in its own venv,
# every dependency pinned exactly in cast-requirements.txt.
COPY cast-requirements.txt .
RUN python3 -m venv /opt/cast && /opt/cast/bin/pip install --no-cache-dir -r cast-requirements.txt

# Copy source and build.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /usr/local/bin/yt-rpi-player .

COPY config.example.yaml /app/config.example.yaml

EXPOSE 8080

# Point this to the host PulseAudio socket when running the container.
ENV PULSE_SERVER=unix:/tmp/pulse-socket

CMD ["yt-rpi-player", "-config", "/app/config.yaml"]
