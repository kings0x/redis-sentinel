# Redis Sentinel Demo

> Two interactive demos showing Redis Sentinel failover and fencing tokens.

## About

A self-contained project to learn and experiment with Redis Sentinel. It sets up a Redis master, two replicas, and three sentinels via Docker Compose, then lets you run interactive demos that show failover in action and how fencing tokens protect against stale writes.

## Tech Stack

- **Go** — Demo apps using `go-redis/v9` with the FailoverClient
- **Redis 7** — Master, replicas, and a 3-node Sentinel cluster
- **Docker Compose** — Single-command infrastructure

## Prerequisites

- Docker (with Compose plugin)
- Go 1.25+

## Quick Start

```bash
docker compose up -d
go run ./cmd/cli
```

## Demos

### 1. Sentinel Failover
Writes a counter to Redis through the Sentinel cluster. Open another terminal, run `docker compose stop redis-master`, and watch Sentinel detect the failure, elect a new leader, and promote a replica. The app reconnects to the new master automatically.

### 2. Fencing Tokens
Two processes race for the same lock:
- **A** acquires the lock (token 1), then stalls for 7s (exceeding the 5s lock TTL).
- **B** polls and acquires the lock after A's lock expires (token 2). Write accepted.
- **A** wakes up and tries to write with its stale token. Redis rejects it: `REJECTED token 1 <= last_seen 2`.

Demonstrates how fencing tokens prevent stale writes from a process that lost its lock.

## Structure

```
├── cmd/
│   ├── cli/        Interactive demo menu
│   ├── main-app/   Sentinel failover client
│   ├── process-a/  Lock holder that stalls (fencing demo)
│   └── process-b/  Lock acquirer after expiry (fencing demo)
├── sentinel.Dockerfile   Sentinel container (stock redis:7-alpine + config)
├── sentinel.conf         Sentinel configuration
├── start-sentinel.sh     Sentinel entrypoint (resolves master IP, announces own IP)
├── Dockerfile            Multi-stage build for Go binaries
└── docker-compose.yml    Infrastructure: master, replicas, sentinels, demo apps
```
