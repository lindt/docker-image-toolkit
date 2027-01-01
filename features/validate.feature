Feature: Validate

  As a developer
  I want a report of what was copied and a probe of the result
  so that a scratch image does not fail later without a hint

  Scenario: report and probe
    Given created a Docker build description like this
      """
      FROM alpine:3.25

      COPY docker-image-toolkit /docker-image-toolkit
      RUN mkdir -p /app/templates /usr/share/zoneinfo /usr/share/locale \
       && echo page > /app/templates/home.html \
       && echo UTC > /usr/share/zoneinfo/UTC \
       && echo en > /usr/share/locale/en
      RUN echo '#!/bin/sh' > /start.sh \
       && echo 'echo hello' >> /start.sh \
       && chmod +x /start.sh
      RUN echo '#!/bin/sh' > /check.sh \
       && echo '/docker-image-toolkit export --path=/export -- /start.sh' >> /check.sh \
       && echo '/docker-image-toolkit validate --path=/export -- /start.sh' >> /check.sh \
       && chmod +x /check.sh

      """
    When I build this docker image
    Then instantiating the image with command «/check.sh» results in
      """
      copied:
      /bin/busybox
      /bin/sh
      /lib/ld-musl-x86_64.so.1
      /start.sh
      not copied:
      /app/templates
      /etc/ssl
      /usr/share/locale
      /usr/share/zoneinfo
      hello
      probe passed: /start.sh
      """

  Scenario: missing command
    When I execute «/bin/docker-image-toolkit validate» and it fails
    Then I get
      """
      Error: nothing to prove: pass a command to run inside --path after --
      """

  Scenario: missing export
    When I execute «/bin/docker-image-toolkit validate -- /bin/echo» and it fails
    Then I get
      """
      Error: cannot read "/export": stat /export: no such file or directory. Pass --path to the directory export wrote
      """
