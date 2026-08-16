.PHONY: help tidy build run test cover docker-up docker-down logs psql

help:
	@echo "Alvos:"
	@echo "  tidy         - go mod tidy"
	@echo "  build        - compila o binário"
	@echo "  run          - roda localmente (precisa do db no docker)"
	@echo "  test         - roda todos os testes"
	@echo "  cover        - roda com cobertura + gera HTML"
	@echo "  docker-up    - sobe api + db"
	@echo "  docker-down  - derruba api + db"
	@echo "  logs         - segue os logs da api"
	@echo "  psql         - abre psql no container do db"

tidy:
	go mod tidy

build:
	CGO_ENABLED=0 go build -o bin/api ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./... -v

cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Abra coverage.html"

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

logs:
	docker compose logs -f api

psql:
	docker compose exec db psql -U starkbank -d starkbank