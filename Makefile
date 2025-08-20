# Runs the main Go application in development mode
run_app:
	go run cmd/main.go -dev

# Runs the development startup script
run_dev_script:
	./run-dev.sh

# Docker commands
docker_build:
	docker build -t build-signature:latest .

docker_build_local:
	./build-docker.sh

docker_dev:
	docker compose -f docker-compose.dev.yaml up --build

docker_prod:
	docker compose up --build

docker_stop_dev:
	docker compose -f docker-compose.dev.yaml down

docker_stop_prod:
	docker compose down

docker_clean:
	docker compose down -v --remove-orphans
	docker compose -f docker-compose.dev.yaml down -v --remove-orphans
	docker system prune -f

# Runs tests with verbose output (no cache)
go_test_verbose:
	go test -v -count=1 ./internal/service/...

go_test_endpoint:
	go test -v -count=1 ./internal/router/...

go_test_handler:
	go test -v -count=1 ./internal/handler/...

# Clean test cache and run tests
go_test_clean:
	go clean -testcache
	go test ./internal/service/...

# Declares targets that are not files
.PHONY: run_app run_dev_script docker_build docker_build_local docker_dev docker_prod docker_stop_dev docker_stop_prod docker_clean go_test_verbose go_test_clean go_test_endpoint go_test_handler
