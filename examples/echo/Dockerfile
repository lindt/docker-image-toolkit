# Smallest working image. Downloads release 0.3.0 for this architecture.
#
#   docker build -f examples/echo/Dockerfile -t hello-min examples/echo
#   docker run --rm hello-min hello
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

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/bin/echo"]
