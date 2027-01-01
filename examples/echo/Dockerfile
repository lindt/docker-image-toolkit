# Smallest working image. Copies the toolkit from the published image.
#
#   docker build -f examples/echo/Dockerfile -t hello-min examples/echo
#   docker run --rm hello-min hello
FROM alpine:3.25 AS development

COPY --from=ghcr.io/lindt/docker-image-toolkit:0.3.0 /docker-image-toolkit /docker-image-toolkit
RUN /docker-image-toolkit export --path=/export -- echo hello

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/bin/echo"]
