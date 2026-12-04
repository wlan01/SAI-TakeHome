# Tiny HTTP Service

A minimal, dependency-free HTTP service written in Go with a `/health` endpoint and a `/greet` endpoint, packaged with Docker Compose for single-command local execution.

## Prerequisites

- Docker and Docker Compose (`docker compose version`)
- `make` and `curl` (optional; standard `docker compose` commands work without `make`)

## Quickstart

Start the service in the background:

```bash
make up
# Or without make:
# docker compose up -d --build
```
<img width="1460" height="755" alt="image" src="https://github.com/user-attachments/assets/b48b4e31-0c47-450c-9494-c627d2f84cb6" />


Check health
```bash
make check
```
<img width="1952" height="209" alt="image" src="https://github.com/user-attachments/assets/f38a1f42-6efa-4ccb-b50e-5a6dfbbad028" />

or query endpoints directly
```bash
curl -i http://localhost:8080/health
# HTTP/1.1 200 OK -> {"status":"ok"}

curl -i "http://localhost:8080/greet?name=Harry"
# HTTP/1.1 200 OK -> {"message":"hello, Alice"}
```

<img width="1012" height="191" alt="image" src="https://github.com/user-attachments/assets/1bc7f3c8-410f-473b-bdab-78d32099254c" />


You can verify crash recovery using `docker kill`
```bash
kill -9 $(docker inspect --format '{{.State.Pid}}' tiny-http-service)
```

<img width="1978" height="493" alt="image" src="https://github.com/user-attachments/assets/f0d6fc00-d9cc-4fde-af14-48dbd4a3b931" />
