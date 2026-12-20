FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY locales /src/locales
COPY web ./
RUN npm run build && chmod -R a+rX dist

FROM golang:1.27-alpine AS server
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY locales ./locales
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /speedware ./cmd/speedware

FROM alpine:3.22
RUN adduser -D -u 10001 app && mkdir /data && chown app:app /data
COPY --from=server /speedware /usr/local/bin/speedware
COPY --from=web /src/web/dist /app/web
ENV PORT=3000 DATA_DIR=/data WEB_DIR=/app/web
USER app
VOLUME ["/data"]
EXPOSE 3000
CMD ["speedware"]
