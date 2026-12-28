-include .env
export

gen-keys:
	openssl rand -hex 16   # access key
	openssl rand -hex 32   # secret key

up:
	docker compose up -d

down:
	docker compose down -v

run:
	go run .

.PHONY: run
