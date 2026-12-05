# Overengineered URL Shortener

## Setup

1. Create a `.env` file in the project root:

```env
SHORTENER_DB_NAME=shortener
SHORTENER_DB_USER=shortener
SHORTENER_DB_PASSWORD=changeme
```

2. Start Postgres:

```sh
docker compose up -d postgres
```

3. Verify the setup:

```sh
./e2e_test.sh
```

4. Run the shortener service:

```sh
./gradlew :shortener:bootRun
```

## Run with Docker

```sh
./gradlew :shortener:bootJar && docker compose up -d --build
```

## Tests

```sh
./gradlew :shortener:test              # unit tests
./gradlew :shortener:integrationTest   # *IT classes, needs Docker (Testcontainers)
./gradlew :shortener:build             # both
./gradlew :shortener:build -x iT       # skip integration tests
```

Name integration test classes `*IT` so they run under `integrationTest`.
