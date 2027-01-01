Feature: Apply

  As a developer
  I want one command to minimize a program and describe the scratch stage
  so that the next image starts from those files

  Scenario: command
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN echo "#!/bin/sh" > /my_command
      RUN chmod +x /my_command

      COPY docker-image-toolkit /docker-image-toolkit
      RUN /docker-image-toolkit apply --path=/export -- /my_command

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

  Scenario: missing command
    When I execute «/bin/docker-image-toolkit apply» and it fails
    Then I get
      """
      Error: nothing to apply. Pass the image command after --, for example -- /usr/bin/my-program
      """
