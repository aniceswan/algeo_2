FROM node:22-alpine AS frontend
WORKDIR /build/frontend
COPY src/frontend/package.json src/frontend/package-lock.json ./
RUN npm ci
COPY src/frontend/ ./
RUN npm run build

FROM golang:1.27.3-alpine AS backend
WORKDIR /build/backend
COPY src/backend/go.mod src/backend/go.sum ./
RUN go mod download
COPY src/backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /build/eigentsar ./cmd

FROM alpine:3.23
WORKDIR /app
RUN apk add --no-cache su-exec busybox-extras
COPY --from=backend /build/eigentsar /app/eigentsar
COPY --from=frontend /build/frontend/dist /app/frontend
COPY railway-start.sh /usr/local/bin/railway-start
RUN chmod 0755 /usr/local/bin/railway-start
ENV HOST=0.0.0.0 \
    PORT=8000 \
    DATASET_DIR=/app/data/dataset \
    FRONTEND_DIST=/app/frontend
USER 0:0
EXPOSE 8000
HEALTHCHECK --interval=10s --timeout=3s --start-period=120s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${PORT}/api/status" || exit 1
ENTRYPOINT ["/usr/local/bin/railway-start"]
