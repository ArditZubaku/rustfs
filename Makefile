-include .env
export

RUSTFS_ENDPOINT ?= http://localhost:9000
MINIO_ENDPOINT  ?= http://localhost:9100

gen-keys:
	openssl rand -hex 16   # access key
	openssl rand -hex 32   # secret key

up: up-rustfs up-minio

up-rustfs:
	docker compose up -d rustfs

up-minio:
	docker compose up -d minio

down:
	docker compose down -v

run: run-rustfs

run-rustfs:
	S3_ENDPOINT=$(RUSTFS_ENDPOINT) go run .

run-minio:
	S3_ENDPOINT=$(MINIO_ENDPOINT) go run .

.PHONY: gen-keys up up-rustfs up-minio down run run-rustfs run-minio
