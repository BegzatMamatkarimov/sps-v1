# syntax=docker/dockerfile:1
# Go API: a static binary in a small image that runs as an unprivileged user.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/api ./cmd/api

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
 && addgroup -S -g 10001 app && adduser -S -u 10001 -G app app \
 && mkdir -p /data/uploads && chown -R app:app /data
COPY --from=build /out/api /usr/local/bin/api
USER app
ENV PORT=8080 UPLOAD_DIR=/data/uploads
EXPOSE 8080
# The image runs the migrations and then the server; `api seed` and `api migrate` can be run on their own.
ENTRYPOINT ["/bin/sh", "-c", "api migrate && exec api serve"]
