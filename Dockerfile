# Stage 1: build the React frontend
FROM node:24-alpine AS web
WORKDIR /web
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: build the Go backend
FROM golang:1.26-alpine AS api
WORKDIR /src
COPY backend/go.mod backend/go.sum* ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

# Stage 3: small runtime image serving the API and the built frontend
FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D app
COPY --from=api /out/server /app/server
COPY --from=web /web/dist /app/public
ENV STATIC_DIR=/app/public
USER app
EXPOSE 8080
CMD ["/app/server"]
