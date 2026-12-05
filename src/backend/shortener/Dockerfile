# syntax=docker/dockerfile:1
# Prebuilt jar: run `./gradlew :shortener:bootJar` first.
# Build context: repository root.

# ---- Stage 1: split the jar into layers ----
FROM eclipse-temurin:26-jre AS extract
WORKDIR /workspace
COPY src/backend/shortener/build/libs/app.jar app.jar
RUN java -Djarmode=tools -jar app.jar extract --layers --launcher --destination /layers

# ---- Stage 2: runtime ----
FROM eclipse-temurin:26-jre
WORKDIR /app

RUN useradd --system --uid 1001 spring
USER spring

COPY --from=extract /layers/dependencies/ ./
COPY --from=extract /layers/spring-boot-loader/ ./
COPY --from=extract /layers/snapshot-dependencies/ ./
COPY --from=extract /layers/application/ ./

EXPOSE 8080
ENTRYPOINT ["java", "org.springframework.boot.loader.launch.JarLauncher"]
