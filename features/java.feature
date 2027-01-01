@disableMissingFeatureDescription
Feature: Java

  # ubuntu, debian, redhat, ...
  @disableTooLongStep
  Scenario: standard
    Given created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN apk add openjdk25-jdk

      RUN mkdir HelloWorld
      RUN echo "package HelloWorld;" > HelloWorld/Main.java \
      && echo "public class Main {" >> HelloWorld/Main.java \
      && echo "public static void main(String[] args) {" >> HelloWorld/Main.java \
      && echo 'System.out.println("huhuhi");' >> HelloWorld/Main.java \
      && echo "}" >> HelloWorld/Main.java \
      && echo "}" >> HelloWorld/Main.java
      RUN echo 'Manifest-version: 1.0' > Manifest.txt \
      && echo 'Created-By: 1.0 (Macagua Corporation)' >> Manifest.txt \
      && echo 'Main-Class: HelloWorld.Main' >> Manifest.txt
      RUN javac HelloWorld/Main.java
      RUN jar cfm Main.jar Manifest.txt HelloWorld HelloWorld/Main.class
      RUN java -jar Main.jar
      ENV LD_LIBRARY_PATH=/usr/lib/jvm/java-25-openjdk/lib/server/

      COPY docker-image-toolkit /docker-image-toolkit
      RUN /docker-image-toolkit export --path=/export -- /usr/lib/jvm/java-25-openjdk/bin/java -jar Main.jar

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then instantiating the image with command «/usr/lib/jvm/java-25-openjdk/bin/java -jar Main.jar» results in
      """
      huhuhi
      """
    Then it contains the following files
      """
      lib/ld-musl-x86_64.so.1
      Main.jar
      usr/lib/jvm/java-25-openjdk/bin/java
      usr/lib/jvm/java-25-openjdk/lib/jvm.cfg
      usr/lib/jvm/java-25-openjdk/lib/libjava.so
      usr/lib/jvm/java-25-openjdk/lib/libjimage.so
      usr/lib/jvm/java-25-openjdk/lib/libjli.so
      ? usr/lib/jvm/java-25-openjdk/lib/libjsvml.so
      usr/lib/jvm/java-25-openjdk/lib/libnet.so
      usr/lib/jvm/java-25-openjdk/lib/libnio.so
      ? usr/lib/jvm/java-25-openjdk/lib/libsleef.so
      ? usr/lib/jvm/java-25-openjdk/lib/libsimdsort.so
      usr/lib/jvm/java-25-openjdk/lib/libzip.so
      usr/lib/jvm/java-25-openjdk/lib/modules
      usr/lib/jvm/java-25-openjdk/lib/server/classes.jsa
      usr/lib/jvm/java-25-openjdk/lib/server/libjvm.so
      usr/lib/libz.so.1
      usr/lib/libz.so.1.4
      """

  @disableTooLongStep @disableUnknownVariable
  Scenario: Spring Boot
    Given a file «pom.xml» is created
      """
      <project xmlns="http://maven.apache.org/POM/4.0.0">
        <modelVersion>4.0.0</modelVersion>
        <parent>
          <groupId>org.springframework.boot</groupId>
          <artifactId>spring-boot-starter-parent</artifactId>
          <version>4.2.1</version>
        </parent>
        <groupId>demo</groupId>
        <artifactId>app</artifactId>
        <version>1.0</version>
        <properties>
          <java.version>25</java.version>
        </properties>
        <dependencies>
          <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter</artifactId>
          </dependency>
        </dependencies>
        <build>
          <plugins>
            <plugin>
              <groupId>org.springframework.boot</groupId>
              <artifactId>spring-boot-maven-plugin</artifactId>
            </plugin>
          </plugins>
        </build>
      </project>
      """
    And a file «App.java» is created
      """
      package demo;

      import org.springframework.boot.CommandLineRunner;
      import org.springframework.boot.SpringApplication;
      import org.springframework.boot.autoconfigure.SpringBootApplication;
      import org.springframework.context.annotation.Bean;

      @SpringBootApplication
      public class App {
          public static void main(String[] args) {
              SpringApplication.run(App.class, args);
          }

          @Bean
          CommandLineRunner hello() {
              return args -> System.out.println("huhuhi");
          }
      }
      """
    And a file «application.properties» is created
      """
      spring.main.banner-mode=off
      spring.main.log-startup-info=false
      logging.level.root=OFF
      """
    And created a Docker build description like this
      """
      FROM alpine:3.25 as development

      RUN apk add --no-cache openjdk25-jdk maven

      COPY pom.xml /src/pom.xml
      COPY App.java /src/src/main/java/demo/App.java
      COPY application.properties /src/src/main/resources/application.properties

      WORKDIR /src
      RUN { mvn -B -DskipTests package || mvn -B -DskipTests package; } && cp target/app-1.0.jar /app.jar

      COPY docker-image-toolkit /docker-image-toolkit
      RUN /docker-image-toolkit export --path=/export -- java -jar /app.jar

      FROM scratch
      COPY --from=development /export /
      """
    When I build this docker image
    Then instantiating the image with command «/usr/lib/jvm/java-25-openjdk/bin/java -jar /app.jar» results in
      """
      huhuhi
      """
    Then it contains the following files
      """
      app.jar
      lib/ld-musl-x86_64.so.1
      usr/bin/java
      usr/lib/jvm/default-jvm/bin/java
      usr/lib/jvm/default-jvm/lib/libjli.so
      usr/lib/jvm/java-25-openjdk/bin/java
      usr/lib/jvm/java-25-openjdk/conf/logging.properties
      usr/lib/jvm/java-25-openjdk/conf/security/java.security
      usr/lib/jvm/java-25-openjdk/lib/jvm.cfg
      usr/lib/jvm/java-25-openjdk/lib/libjava.so
      usr/lib/jvm/java-25-openjdk/lib/libjimage.so
      usr/lib/jvm/java-25-openjdk/lib/libjli.so
      ? usr/lib/jvm/java-25-openjdk/lib/libjsvml.so
      usr/lib/jvm/java-25-openjdk/lib/libnet.so
      usr/lib/jvm/java-25-openjdk/lib/libnio.so
      ? usr/lib/jvm/java-25-openjdk/lib/libsleef.so
      ? usr/lib/jvm/java-25-openjdk/lib/libsimdsort.so
      usr/lib/jvm/java-25-openjdk/lib/libzip.so
      usr/lib/jvm/java-25-openjdk/lib/modules
      usr/lib/jvm/java-25-openjdk/lib/server/classes.jsa
      usr/lib/jvm/java-25-openjdk/lib/server/libjvm.so
      usr/lib/jvm/java-25-openjdk/lib/tzdb.dat
      usr/lib/jvm/java-25-openjdk/release
      usr/lib/libz.so.1
      usr/lib/libz.so.1.4
      """
