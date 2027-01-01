Feature: Report Unused

  As a developer
  I want to see files a command did not open
  so that I can drop them from an image

  @disableTooLongStep
  Scenario: standard
    Given created a Docker build description like this
      """
      FROM alpine:3.25

      COPY docker-image-toolkit /docker-image-toolkit
      RUN echo "#!/bin/sh" > /start.sh \
       && echo "echo hello" >> /start.sh \
       && chmod +x /start.sh
      RUN mkdir -p /app && echo noise > /app/extra.txt

      """
    When I build this docker image
    Then instantiating the image with command «/docker-image-toolkit unused --within /app -- /start.sh» results in
      """
      hello
      /app/extra.txt
      """
