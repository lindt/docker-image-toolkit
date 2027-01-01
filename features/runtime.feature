Feature: Later files

  The next request opens files the first run never touched.
  The extra set keeps certificates, time zones, and name lookup,
  and a probe waits until the server answers.

  Scenario: Certificates, time zones, and name lookup
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN mkdir -p /etc/ssl/certs /usr/share/zoneinfo/Etc /lib \
       && echo cert > /etc/ssl/certs/ca-certificates.crt \
       && echo zone > /usr/share/zoneinfo/Etc/UTC \
       && echo '#!/bin/sh' > /my_command \
       && echo 'echo hi' >> /my_command \
       && chmod +x /my_command \
       && echo lib > /lib/libnss_dns.so.2

      COPY docker-image-toolkit /docker-image-toolkit
      RUN /docker-image-toolkit export --runtime --path=/export -- /my_command

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/sh
      lib/ld-musl-x86_64.so.1
      lib/libnss_dns.so.2
      my_command
      usr/share/zoneinfo/Etc/UTC
      """

  Scenario: probe waits until the server answers
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN echo hello > /my_file

      COPY docker-image-toolkit /docker-image-toolkit
      RUN /docker-image-toolkit export --path=/export \
        --probe "test -f /ready" -- \
        sh -c "sleep 3; touch /ready; cat /my_file; sleep 30"

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/cat
      bin/sh
      bin/sleep
      bin/touch
      lib/ld-musl-x86_64.so.1
      my_file
      ready
      """
