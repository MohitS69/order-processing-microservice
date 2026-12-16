# Taste

## Configuration & Tooling

- Prefers service configuration to live in per-service YAML files (loaded via Go config structs with mapstructure tags) rather than being supplied purely through environment variables; env vars are expected to be reflected in / backed by the YAML config. Confidence: 0.6

## Testing

- Integration tests should exercise real infrastructure via testcontainers (e.g. Kafka/Mongo containers) instead of mocking the infrastructure layer. Confidence: 0.6

## Architecture

- Keep `cmd/main.go` minimal: application setup/wiring (DI container, route registration, HTTP server, run/shutdown) belongs in a reusable package that both main and tests call, so tests reuse the real bootstrap (with DI overrides) instead of re-assembling handlers, routers, and servers by hand. Confidence: 0.75
