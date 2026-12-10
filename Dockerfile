# syntax=docker/dockerfile:1

# 1) Build the Vue app
FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npx vite build

# 2) Build the Go server with the app embedded (standard library only, no module downloads)
FROM golang:1.24-alpine AS server
ARG VERSION=dev
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
COPY --from=web /src/web/dist ./internal/webui/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /out/pulso ./cmd/pulso \
 && mkdir /data-skel

# 3) Minimal runtime image
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=server /out/pulso /pulso
COPY --from=server --chown=65532:65532 /data-skel /data
ENV PULSO_ADDR=:8080 PULSO_DATA=/data
VOLUME /data
EXPOSE 8080
USER 65532:65532
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/pulso", "healthcheck"]
ENTRYPOINT ["/pulso"]
