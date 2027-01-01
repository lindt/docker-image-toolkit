@disableMissingFeatureDescription @disableUseOutline
Feature: Dry Run

  Scenario: used files
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN echo "#!/bin/sh" > /my_command
      RUN chmod +x /my_command

      COPY docker-image-toolkit /docker-image-toolkit

      RUN /docker-image-toolkit export --path=/export -- ./my_command

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/sh
      lib/ld-musl-x86_64.so.1
      my_command
      """

  @disableUnknownVariable
  Scenario: write only file
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN mkdir -p /var/log/app \
       && echo hello > /my_file \
       && echo '#!/bin/sh' > /my_command \
       && echo 'read line < /my_file' >> /my_command \
       && echo 'echo out > /var/log/app/out' >> /my_command \
       && chmod +x /my_command

      COPY docker-image-toolkit /docker-image-toolkit
      RUN /docker-image-toolkit export --path=/export -- /my_command

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then it contains the following files
      """
      bin/busybox
      bin/sh
      lib/ld-musl-x86_64.so.1
      my_command
      my_file
      """
