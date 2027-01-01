# syntax=docker/dockerfile:1
#
# Build this on a runner of the target architecture.
# An emulated stage starts the toolkit and ptrace then hangs or lies.
#
#   docker buildx build --platform linux/amd64 -f examples/multiarch/Dockerfile -t my-app:amd64 --load .
#   docker buildx build --platform linux/arm64 -f examples/multiarch/Dockerfile -t my-app:arm64 --load .
FROM --platform=$BUILDPLATFORM golang:1.24.4 AS toolkit

WORKDIR /src
COPY src/ ./
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH GOTOOLCHAIN=local \
    go build -trimpath -ldflags '-extldflags "-static"' -o /docker-image-toolkit .

FROM alpine:3.25 AS development

COPY --from=toolkit /docker-image-toolkit /docker-image-toolkit
RUN /docker-image-toolkit export --path=/export -- echo hello
RUN /docker-image-toolkit validate --path=/export -- /bin/echo hello

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/bin/echo"]
