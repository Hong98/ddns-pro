# Stage 1: Build Go binary
FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine AS builder
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG VERSION

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN APP_VER="${VERSION:-$(tr -d '[:space:]' < VERSION 2>/dev/null || echo DEV)}" && \
    GOARM=$(echo "${TARGETVARIANT}" | sed 's/v//') \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w -X main.version=${APP_VER}" -o /out/ddns-pro .

# Stage 2: Runtime image
FROM alpine:3.25
LABEL name=ddns-pro
LABEL url=https://github.com/Hong98/ddns-pro
LABEL org.opencontainers.image.source=https://github.com/Hong98/ddns-pro
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates tzdata

WORKDIR /app
COPY --from=builder /out/ddns-pro /app/ddns-pro
ENV TZ=Asia/Ho_Chi_Minh
EXPOSE 9876
ENTRYPOINT ["/app/ddns-pro"]
CMD ["-l", ":9876", "-f", "300"]
