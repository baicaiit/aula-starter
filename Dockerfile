FROM golang:1.27.3 AS build
WORKDIR /src
ENV GOWORK=off
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /aula .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates poppler-utils tesseract-ocr \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --uid 10001 --create-home aula \
    && mkdir -p /app/config /app/storage /app/plugins \
    && chown -R aula:aula /app
WORKDIR /app
COPY --from=build /aula /usr/local/bin/aula
COPY --from=build /src/public/ /app/public/
USER aula
ENV AULA_ROOT=/app AULA_ADDR=:8080 AULA_RESTART_MODE=supervisor
EXPOSE 8080
VOLUME ["/app/config", "/app/storage", "/app/plugins"]
ENTRYPOINT ["/usr/local/bin/aula"]
