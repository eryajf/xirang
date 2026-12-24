FROM node:22-alpine AS ui-builder
ENV HUSKY=0
RUN corepack enable
WORKDIR /src/ui
COPY ui/package.json ui/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY ui/ ./
RUN pnpm build

FROM golang:1.27-alpine AS go-builder
RUN apk add --no-cache ca-certificates git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=ui-builder /src/ui/dist ./ui/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/xirang ./main.go

FROM alpine:3.21
RUN addgroup -S xirang && adduser -S -G xirang xirang \
    && mkdir -p /app/data/uploads/branding /app/data/uploads/files \
    && chown -R xirang:xirang /app
WORKDIR /app
COPY --from=go-builder /out/xirang /app/xirang
USER xirang
ENV SYSTEM_MODE=release \
    COOKIE_SECURE=true \
    ENABLE_REFERENCE_MENUS=false
EXPOSE 8888
VOLUME ["/app/data"]
ENTRYPOINT ["/app/xirang"]
