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

# The base image lags behind Ubuntu's security fixes: apply them here.
# pebble is a Go tool shipped in the base image that the app never runs; it was built
# with an old, vulnerable Go and isn't a package, so upgrading can't fix it.
RUN apt-get update \
 && apt-get upgrade -y --no-install-recommends \
 && rm -rf /var/lib/apt/lists/* /usr/bin/pebble

RUN groupadd --system --gid 1001 spring \
 && useradd --system --uid 1001 --gid 1001 spring
# Numeric, not the name: Kubernetes can only verify runAsNonRoot from a numeric user
USER 1001:1001

COPY --from=extract /layers/dependencies/ ./
COPY --from=extract /layers/spring-boot-loader/ ./
COPY --from=extract /layers/snapshot-dependencies/ ./
COPY --from=extract /layers/application/ ./

EXPOSE 8080
ENTRYPOINT ["java", "org.springframework.boot.loader.launch.JarLauncher"]
