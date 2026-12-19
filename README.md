# Backend

A small REST API written in Go to manage tasks. The project includes tests, a CI/CD pipeline, a Docker image, Kubernetes files, metrics, JSON logs, request tracing and security scans.

Tasks are stored in memory, so they are lost when the program restarts.

[![ci](https://github.com/wassimkraiem243/backend/actions/workflows/ci.yml/badge.svg)](https://github.com/wassimkraiem243/backend/actions/workflows/ci.yml)

## Architecture

```text
client  ->  Service  ->  backend pods (2 replicas)  ->  /metrics  <-  Prometheus  ->  Grafana
GitHub pull request  ->  CI (test, SAST, DAST)  ->  Docker Hub  ->  deploy to kind
```

## Prerequisites

| Tool | Used for |
| --- | --- |
| Go 1.27 | Running and testing the API |
| Docker with Compose | Container image and the monitoring stack |
| kind and kubectl | Local Kubernetes cluster |
| curl | Trying the API |

## Run locally

```bash
git clone https://github.com/wassimkraiem243/backend.git
cd backend
go run .
```

The server listens on port 8080. In a second terminal:

```bash
curl -i http://localhost:8080/health
```

## Run the tests

```bash
go test ./... -race -cover
```

## Docker

Build and start the API together with Prometheus and Grafana:

```bash
docker compose up --build
```

Or pull the published image and run it alone:

```bash
docker run -p 8080:8080 wassimkraiem/backend:latest
```

| Service | Address |
| --- | --- |
| API | http://localhost:8080 |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3000 (user `admin`, password `admin`) |

In Grafana, add a Prometheus data source with the URL `http://prometheus:9090`.

## Kubernetes

```bash
kind create cluster --name backend
kubectl apply -f k8s/
kubectl rollout status deployment/backend
kubectl port-forward svc/backend 8080:80
```

Then call the API on `http://localhost:8080`. The deployment runs two replicas with readiness and liveness probes on `/health` and CPU and memory limits.

Each replica has its own memory, so a task created in one pod may not be found by the other pod.

To clean up: `kind delete cluster --name backend`

## API reference

| Request | Success | Errors |
| --- | --- | --- |
| `GET /health` | 200 | none |
| `POST /tasks` | 201 | 400 when the body is invalid or the title is missing |
| `GET /tasks` | 200 | none |
| `GET /tasks/{id}` | 200 | 404 when the task does not exist |
| `DELETE /tasks/{id}` | 204 | 404 when the task does not exist |
| `GET /metrics` | 200 | none |

```bash
# create a task (201)
curl -i -X POST localhost:8080/tasks -d '{"title":"learn devops"}'
# {"id":1,"title":"learn devops","done":false}

# list tasks (200)
curl -i localhost:8080/tasks

# get one task (200) and a missing one (404)
curl -i localhost:8080/tasks/1
curl -i localhost:8080/tasks/999

# invalid request (400)
curl -i -X POST localhost:8080/tasks -d '{}'

# delete a task (204)
curl -i -X DELETE localhost:8080/tasks/1
```

## Observability

**Metrics.** `GET /metrics` exposes `http_requests_total` (labelled by method, route and status) and `http_request_duration_seconds` (a histogram). Routes are recorded as patterns such as `GET /tasks/{id}`, which keeps the number of metric series small.

Useful queries for Grafana:

```text
rate(http_requests_total[1m])
histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le))
```

**Logs.** Every request produces one JSON line. Requests with a status of 400 or higher are logged at level ERROR.

```json
{"time":"2026-12-19T20:00:00Z","level":"INFO","msg":"request","trace_id":"demo-123","method":"GET","path":"/health","status":200,"duration_ms":0}
```

**Tracing.** Each request gets an ID that is returned in the `X-Trace-Id` response header and written to the log line. If the caller sends its own `X-Trace-Id`, it is reused, so one request can be followed through the logs.

```bash
curl -i -H "X-Trace-Id: demo-123" localhost:8080/health
docker compose logs api | grep demo-123
```

## CI/CD pipeline

The workflow in `.github/workflows/ci.yml` runs on every pull request and on every push to `main`.

| Job | What it does | Runs when |
| --- | --- | --- |
| `test` | Builds, vets and tests the code with the race detector | always |
| `sast` | Scans the source with gosec and uploads the report | always |
| `dast` | Starts the container and scans it with OWASP ZAP | after `test` |
| `docker` | Builds and pushes the image to Docker Hub, tagged `latest` and with the commit SHA | on `main`, after `test` and `sast` |
| `deploy` | Creates a temporary kind cluster, deploys the image and runs a smoke test | on `main`, after `docker` and `dast` |

The repository needs two secrets: `DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN`.

## Security scans

Open the finished run in the Actions tab and download the artifacts:

- `gosec-report` is the static scan of the source code (SAST).
- `zap-report` is the runtime scan of the running container (DAST). Open the HTML file in a browser.

To run them locally:

```bash
gosec ./...
docker compose up -d api
docker run --rm --network host -v $(pwd)/zap:/zap/wrk:rw ghcr.io/zaproxy/zaproxy:stable zap-baseline.py -t http://localhost:8080 -r zap-report.html -I
```

## Project layout

| Path | Contents |
| --- | --- |
| `main.go` | Server, routes and task handlers |
| `observe.go` | Middleware for metrics, logs, tracing and security headers |
| `main_test.go` | Unit tests |
| `Dockerfile`, `docker-compose.yml` | Container image and local stack |
| `prometheus.yml` | Prometheus scrape configuration |
| `k8s/` | Kubernetes Deployment and Service |
| `.github/workflows/ci.yml` | CI/CD pipeline |
| `docs/` | Final report and evidence |