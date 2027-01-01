# syntax=docker/dockerfile:1
#
# The toolkit image. The binary is cross-compiled here, so one machine can
# publish linux/amd64 and linux/arm64. ptrace runs later, in the image that
# copies this binary, and that stage has to be the real architecture.
#
#   docker buildx build --platform linux/amd64,linux/arm64 \
#     -t ghcr.io/lindt/docker-image-toolkit:0.4.0 --push .
FROM --platform=$BUILDPLATFORM golang:1.24.4 AS build

ARG TARGETARCH
WORKDIR /src
COPY src/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH \
    go build -trimpath -ldflags '-s -w -extldflags "-static"' \
    -o /docker-image-toolkit .

FROM scratch
ARG TOOLKIT_VERSION=0.4.0
LABEL org.opencontainers.image.source=https://github.com/lindt/docker-image-toolkit \
      org.opencontainers.image.version=$TOOLKIT_VERSION \
      org.opencontainers.image.licenses=GPL-3.0-only \
      org.opencontainers.image.description="Trace a command and copy the files it needs"
COPY --from=build /docker-image-toolkit /docker-image-toolkit
ENTRYPOINT ["/docker-image-toolkit"]
