# syntax=docker/dockerfile:1
# Build context: src/backend/traffic-simulator.

# ---- Stage 1: compile ----
FROM golang:1.27 AS build
WORKDIR /src

# Dependencies first, so this layer is reused until go.mod changes
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0: fully static binary, needed because distroless/static has no C library
RUN CGO_ENABLED=0 go build -o /simulator .

# ---- Stage 2: runtime ----
# Only the binary: no shell, no package manager. :nonroot runs as uid 65532.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /simulator /simulator

EXPOSE 8080
ENTRYPOINT ["/simulator"]
