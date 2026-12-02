# Local Loki logging stack

Start Loki, Grafana Alloy, and Grafana from the repository root:

```sh
docker compose -f cmd/tools/loki/docker-compose.yaml up -d
```

Alloy discovers and forwards Docker container logs to Loki. Grafana is at
<http://localhost:3000> (default login `admin` / `admin`); set
`GRAFANA_ADMIN_USER` and `GRAFANA_ADMIN_PASSWORD` in the environment to choose
different local credentials. Loki's data source is provisioned automatically.

In Grafana, open **Explore**, choose **Loki**, and query:

```logql
{job="docker"}
```

The `container` label identifies each Docker container. Loki readiness is at
<http://localhost:3100/ready>; Alloy's UI is at <http://localhost:12345>.

Stop the stack and keep stored data with:

```sh
docker compose -f cmd/tools/loki/docker-compose.yaml down
```

Add `--volumes` only when you want to delete Loki's logs, Grafana's state, and
Alloy's stored state. This local development stack has no Loki authentication.
