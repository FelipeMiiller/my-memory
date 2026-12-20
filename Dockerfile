FROM node:22-alpine AS viewer
WORKDIR /src/viewer
COPY viewer/package*.json ./
RUN npm ci
COPY viewer/ ./
RUN npm run build:pwa
FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=viewer /src/viewer/dist-pwa ./viewer/dist-pwa
RUN CGO_ENABLED=1 go build -tags onnx -o /out/mem ./cmd/mem && HOME=/out /out/mem embed download
FROM debian:bookworm-slim
RUN useradd -u 10001 app && apt-get update && apt-get install -y --no-install-recommends ca-certificates postgresql-client wget && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/mem /usr/local/bin/mem
COPY --from=build --chown=app:app /out/.memory /home/app/.memory
ENV HOME=/home/app
COPY --from=viewer /src/viewer/dist-pwa /app/dist-pwa
USER app
EXPOSE 8080
ENTRYPOINT ["mem"]
CMD ["serve"]
