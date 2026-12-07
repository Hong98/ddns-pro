# Stage 1: Build Go binary
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS builder
ARG TARGETOS
ARG TARGETARCH
ARG TARGETVARIANT
ARG VERSION=DEV

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN GOARM=$(echo "${TARGETVARIANT}" | sed 's/v//') \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/ddns-go .

# Stage 2: Runtime image
FROM alpine:latest
LABEL name=ddns-pro
LABEL url=https://github.com/Hong98/ddns-pro
RUN apk add --no-cache curl grep tzdata

WORKDIR /app
COPY --from=builder /out/ddns-go /app/ddns-go
ENV TZ=Asia/Ho_Chi_Minh
EXPOSE 9876
ENTRYPOINT ["/app/ddns-go"]
CMD ["-l", ":9876", "-f", "300"]
