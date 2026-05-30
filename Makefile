.PHONY: help generate-go-sum build up down logs clean

help:
	@echo "Available commands:"
	@echo "  generate-go-sum  - Generate go.sum file using Docker"
	@echo "  build           - Build all Docker images"
	@echo "  up             - Start all services (build if needed)"
	@echo "  down           - Stop all services"
	@echo "  logs           - View logs from all services"
	@echo "  clean          - Stop services and remove volumes (reset database)"

generate-go-sum:
	docker run --rm -v "$(CURDIR)/backend:/app" -w /app golang:1.22-alpine sh -c 'go env -w GOPROXY=https://goproxy.cn,direct && go mod tidy'

build: generate-go-sum
	docker-compose build

up:
	docker-compose up -d --build

down:
	docker-compose down

logs:
	docker-compose logs -f

clean:
	docker-compose down -v
