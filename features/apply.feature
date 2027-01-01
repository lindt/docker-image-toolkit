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

  @disableTooLongStep
  Scenario: tag without an image
    When I execute «/bin/docker-image-toolkit apply --tag t -- /bin/true» and it fails
    Then I get
      """
      Error: nothing to read. Pass --from with the image that contains the command, for example --from alpine:3.25
      """

  @disableTooLongStep
  Scenario: image without a tag
    When I execute «/bin/docker-image-toolkit apply --from alpine -- /bin/true» and it fails
    Then I get
      """
      Error: nothing to name. Pass --tag with the name of the image to write, for example --tag my-program:min
      """
