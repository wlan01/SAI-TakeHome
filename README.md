# SAI-TakeHome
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


