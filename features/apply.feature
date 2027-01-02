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

  Scenario: Runs as a user other than root
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      COPY docker-image-toolkit /docker-image-toolkit
      RUN /docker-image-toolkit export --path=/export -- /usr/bin/id -u

      FROM scratch
      COPY --from=development /export /
      ENTRYPOINT ["/usr/bin/id"]
      """
    When I build this docker image
    Then instantiating the image as user «65534:65534» with command «-u» results in
      """
      65534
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

  @disableTooLongStep
  Scenario: Files the next run can still need
    Given created a Docker build description like this
      """
      FROM alpine:3.25

      RUN mkdir -p /app/templates /usr/share/zoneinfo \
       && echo page > /app/templates/home.html \
       && echo UTC > /usr/share/zoneinfo/UTC
      RUN echo '#!/bin/sh' > /start.sh \
       && echo 'echo hello' >> /start.sh \
       && chmod +x /start.sh

      COPY docker-image-toolkit /docker-image-toolkit
      """
    When I build this docker image
    Then instantiating the image with command «/docker-image-toolkit apply --path=/export -- /start.sh» results in
      """
      FROM scratch
      COPY --from=development /export /
      ENTRYPOINT ["/start.sh"]
      not copied:
      /app/templates
      /etc/ssl
      /usr/share/zoneinfo
      """

  @disableTooLongStep
  Scenario: Tagged image prints how to run it
    When I apply «/bin/docker-image-toolkit apply --tag dit-feature-echo --from alpine:3.25 -- /bin/sh -c "mkdir -p /var/log && echo x >/var/log/out"» with the builder
    Then I get
      """
      wrote dit-feature-echo
      docker run --rm --mount type=tmpfs,destination=/var/log dit-feature-echo
      not copied:
      /etc/ssl
      """
