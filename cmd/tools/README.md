# Local infrastructure Compose files

Start each service from the repository root:

```sh
docker compose -f cmd/tools/postgresql/docker-compose.yaml up -d
docker compose -f cmd/tools/redpanda/docker-compose.yaml up -d
```

PostgreSQL is exposed on `localhost:5433` so it can run alongside the database
in the root Compose stack. Redpanda accepts host Kafka connections on
`localhost:19092`; Redpanda Console is available at `http://localhost:18080`.

Stop a service with the matching Compose file and `down`. Add `--volumes` only
when you want to delete its persisted data.
