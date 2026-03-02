
# README

## Requirements

1. Docker, helm, kubectl, make, curl

## Build

1. Update Docker registry path to push Docker images to.
2. Run `make build_images_dev` or `make build_images_prod`

## Deploy

1. Update helm charts according to your setup.
2. Run `make deploy_dev` or `make deploy_prod`

## CPU testing

Use `curl` from a local machine or a server to trigger compute tasks.

Usage example: `curl https://dev.example.com/api/v1/compute?threads=1&multiplier=1`

- `/api/v1/compute` HTTP `GET` endpoint to invoke the compute task.
- `multiplier` controls intensity of the compute task. More the value, more compute cycles will happen taking more CPU time consumed. See `internal/api/compute.go` L14.
- `threads` controls concurrent threads number for the compute task. More threads allows to utilize multiple cores (if available).
