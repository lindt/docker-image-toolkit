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

  @disableTooLongStep
  Scenario: Rejects a name in place of a numeric id
    When I execute «/bin/docker-image-toolkit apply --user nobody -- /bin/true» and it fails
    Then I get
      """
      Error: nothing to switch to. Pass --user as a numeric id, for example --user 65534:65534
      """

  @disableTooLongStep
  Scenario: Prints the user on the run command
    When I apply «/bin/docker-image-toolkit apply --user 65534:65534 --tag dit-feature-user --from alpine:3.25 -- /bin/true» with the builder
    Then I get
      """
      wrote dit-feature-user
      docker run --rm --user 65534:65534 --cap-drop=ALL --security-opt no-new-privileges dit-feature-user
      not copied:
      /etc/ssl
      """

  @disableTooLongStep
  Scenario: Names a file that changes owner
    Given created a Docker build description like this
      """
      FROM alpine:3.25

      RUN mkdir -p /opt/app \
       && echo '#!/bin/sh' > /opt/app/helper \
       && chmod 4755 /opt/app/helper

      COPY docker-image-toolkit /docker-image-toolkit
      """
    When I build this docker image
    Then instantiating the image with command «/docker-image-toolkit apply --path=/export --user 65534:65534 --config /opt/app -- /bin/true» results in
      """
      FROM scratch
      COPY --chown=65534:65534 --from=development /export /
      ENTRYPOINT ["/bin/true"]
      USER 65534:65534
      not copied:
      /etc/ssl
      setuid file /opt/app/helper is still in the image. The run command keeps it from changing user.
      """

  @disableTooLongStep
  Scenario: Names a low port
    Given created a Docker build description like this
      """
      FROM alpine:3.25

      COPY docker-image-toolkit /docker-image-toolkit
      """
    When I build this docker image
    Then instantiating the image with command «/docker-image-toolkit apply --path=/export --user 65534:65534 --probe true -- /bin/busybox nc -l -p 80» results in
      """
      FROM scratch
      COPY --chown=65534:65534 --from=development /export /
      ENTRYPOINT ["/bin/busybox"]
      CMD ["nc", "-l", "-p", "80"]
      USER 65534:65534
      not copied:
      /etc/ssl
      port 80 is below 1024. Use a higher port, or add --cap-add NET_BIND_SERVICE to the run command.
      """
