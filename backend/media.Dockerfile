FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/media ./cmd/media
COPY internal/media ./internal/media
RUN CGO_ENABLED=0 go build -trimpath -o /media-server ./cmd/media

FROM alpine:3.23
RUN apk add --no-cache ffmpeg && mkdir /data && chown 10001:10001 /data
COPY --from=build /media-server /usr/local/bin/media-server
USER 10001:10001
ENTRYPOINT ["media-server"]
