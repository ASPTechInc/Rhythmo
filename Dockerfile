# Builds the Spring Boot web application. Run from the project root:
# docker build -t rhythmo-web .

# Stage 1: Build the application
FROM maven:3.10-eclipse-temurin-25-alpine AS build
WORKDIR /app
COPY web/pom.xml .
RUN mvn -B -ntp dependency:go-offline
COPY web/src ./src
# The settings window shows these; the build looks for them in the folder above
COPY CHANGELOG.md PRIVACY_POLICY.md LICENSE /
RUN mvn -B -ntp package -DskipTests

# Stage 2: Create the runtime image
FROM eclipse-temurin:25-jre-alpine
WORKDIR /app
RUN addgroup -S rhythmo && adduser -S rhythmo -G rhythmo
COPY --from=build /app/target/*.jar app.jar
USER rhythmo
ENV SERVER_ADDRESS=0.0.0.0
EXPOSE 8080
ENTRYPOINT ["java", "-jar", "app.jar"]
