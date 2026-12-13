# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27
ARG ALPINE_VERSION=3.25

FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS builder

ARG TARGETOS=linux
ARG TARGETARCH
ARG VERSION=dev

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS="${TARGETOS:-linux}" GOARCH="${TARGETARCH:-$(go env GOARCH)}" \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/lazyopenspec .

FROM alpine:${ALPINE_VERSION}

ARG VERSION=dev
ARG VCS_REF=""
ARG BUILD_DATE=""

LABEL org.opencontainers.image.title="lazyopenspec" \
      org.opencontainers.image.description="A lazygit-style terminal viewer for OpenSpec repositories" \
      org.opencontainers.image.url="https://github.com/olegbilovus/lazyopenspec" \
      org.opencontainers.image.source="https://github.com/olegbilovus/lazyopenspec" \
      org.opencontainers.image.documentation="https://github.com/olegbilovus/lazyopenspec#readme" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${VCS_REF}" \
      org.opencontainers.image.created="${BUILD_DATE}"

# git is optional for lazyopenspec, but bundling it enables branch, dirty
# markers, and `d` git diff inside isolated containers. Setting safe.directory=*
# avoids Git dubious-ownership errors on bind-mounted host or sandbox volumes.
RUN apk upgrade --no-cache \
    && apk add --no-cache git \
    && git config --system safe.directory '*'

COPY --from=builder /out/lazyopenspec /usr/local/bin/lazyopenspec

ENV TERM=xterm-256color \
    COLORTERM=truecolor

WORKDIR /workspace

ENTRYPOINT ["lazyopenspec"]
