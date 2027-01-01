# Smallest working image. From the repository root:
#
#   bin/build_elf
#   docker build -f examples/echo/Dockerfile -t hello-min .
#   docker run --rm hello-min hello
FROM alpine:3.25 AS development

COPY build/docker-image-toolkit /docker-image-toolkit
RUN /docker-image-toolkit export --path=/export -- echo hello

FROM scratch
COPY --from=development /export /
ENTRYPOINT ["/bin/echo"]
