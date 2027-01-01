Feature: Inspect

  As a developer
  I want to see which files in the container a command left untouched
  so that I can tell a whole directory was unused

  @disableTooLongStep @disableUnknownVariable
  Scenario: unused directory
    Given created a Docker build description like this
      """
      FROM alpine:3.25

      COPY docker-image-toolkit /docker-image-toolkit
      RUN mkdir -p /app/keep /app/skip \
       && echo hello > /app/keep/used \
       && echo a > /app/skip/a \
       && echo b > /app/skip/b \
       && echo '#!/bin/sh' > /start.sh \
       && echo 'read line < /app/keep/used' >> /start.sh \
       && chmod +x /start.sh
      """
    When I build this docker image
    Then instantiating the image with command «/docker-image-toolkit inspect --within /app -- /start.sh» results in
      """
      unused:
      /app/skip
      """
