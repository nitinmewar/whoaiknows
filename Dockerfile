# The React app is built first and embedded into the Go binary, so the final
# image is one static binary with no runtime dependencies.
FROM node:22-alpine AS frontend
WORKDIR /app
COPY frontend/package.json frontend/package-lock.json frontend/
RUN cd frontend && npm ci
COPY frontend frontend
RUN cd frontend && npm run build

FROM golang:1.25-alpine AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/internal/api/dist internal/api/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /geo ./cmd/geo

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -u 10001 geo
USER geo
COPY --from=backend /geo /geo
EXPOSE 8080
CMD ["/geo", "serve"]
