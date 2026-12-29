FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:3
# FFmpeg makes the smaller versions offered under Quality.
RUN apk add --no-cache ca-certificates ffmpeg
COPY --from=build /server /server
# Inside the container network only; Compose does not publish this port.
ENV CINEMATHEQUE_ADDR=0.0.0.0:8080 CINEMATHEQUE_DATA_DIR=/data CINEMATHEQUE_CONVERT_DIR=/convert
RUN install -d -o nobody -g nobody -m 700 /data /convert
USER nobody
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s CMD wget -qO /dev/null http://127.0.0.1:8080/api/v1/health || exit 1
ENTRYPOINT ["/server"]
