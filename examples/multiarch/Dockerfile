# syntax=docker/dockerfile:1
#
# Build this on a runner of the target architecture.
# An emulated stage starts the toolkit and ptrace then hangs or lies.
# The toolkit itself comes from release 0.3.0 for $TARGETARCH.
#
#   docker buildx build --platform linux/amd64 -f examples/multiarch/Dockerfile -t my-app:amd64 --load .
#   docker buildx build --platform linux/arm64 -f examples/multiarch/Dockerfile -t my-app:arm64 --load .
FROM alpine:3.25 AS development

ARG TARGETARCH
ARG TOOLKIT_VERSION=0.3.0
ADD https://github.com/lindt/docker-image-toolkit/releases/download/${TOOLKIT_VERSION}/docker-image-toolkit-${TOOLKIT_VERSION}-linux-${TARGETARCH} /docker-image-toolkit
RUN chmod +x /docker-image-toolkit \
 && case "$TARGETARCH" in \
      amd64) echo "f9dcb6c22075191785d1a2c45b0f55c8c228d81cf6a0b97f956364b6a2426679  /docker-image-toolkit" ;; \
      arm64) echo "9d86e5a980a408a1701dd4f4f4f3609086aec26f8256b7e2184128e84f73ec70  /docker-image-toolkit" ;; \
      *) echo "no release binary for linux/$TARGETARCH" >&2; exit 1 ;; \
    esac | sha256sum -c -
RUN /docker-image-toolkit export --path=/export -- echo hello
RUN /docker-image-toolkit validate --path=/export -- /bin/echo hello

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/bin/echo"]
