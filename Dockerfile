ARG APP_VERSION=dev

FROM node:24-alpine AS frontend-build
WORKDIR /app

COPY frontend/package*.json ./
RUN npm ci

COPY frontend/ ./
ARG APP_VERSION
RUN VITE_APP_VERSION=$APP_VERSION npm run build

FROM golang:1.26-alpine AS go-build
WORKDIR /src

COPY api-go/go.mod api-go/go.sum ./
RUN go mod download

COPY api-go/ ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/spending-tracker-api .

FROM alpine:3.20 AS runtime
WORKDIR /app

RUN addgroup -S appgroup \
	&& adduser -S appuser -G appgroup \
	&& mkdir -p /app/App_Data /app/public \
	&& chown -R appuser:appgroup /app

COPY --from=go-build /out/spending-tracker-api /app/spending-tracker-api

ARG APP_VERSION
ENV PORT=7004 \
	STATIC_DIR=/app/public \
	SPENDING_TRACKER_DB_PATH=/app/App_Data/spending-tracker.db \
	APP_VERSION=$APP_VERSION

EXPOSE 7004

USER appuser

ENTRYPOINT ["/app/spending-tracker-api"]

FROM runtime AS web
COPY --from=frontend-build /app/dist /app/public