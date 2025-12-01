.PHONY: help build test lint clean docker-build docker-push deploy install-tools

# Variables
GO_VERSION := 1.22
PROJECT_NAME := catalyst-platform
DOCKER_REGISTRY := ghcr.io
DOCKER_ORG := catalyst
VERSION := $(shell git describe --tags --always --dirty)
COMMIT := $(shell git rev-parse --short HEAD)
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')

# Ensure go/bin is in PATH
export PATH := $(HOME)/go/bin:$(PATH)

# Services
SERVICES := sdp-core umh-core firewall-service interactive-gateway compliance-service messaging-hub ocs workflow-engine

# Build flags
LDFLAGS := -ldflags "-X main.Version=$(VERSION) -X main.Commit=$(COMMIT) -X main.BuildTime=$(BUILD_TIME) -w -s"
BUILD_FLAGS := -trimpath -tags netgo

# Colors for output
COLOR_RESET := \033[0m
COLOR_BOLD := \033[1m
COLOR_GREEN := \033[32m
COLOR_YELLOW := \033[33m
COLOR_BLUE := \033[34m

## help: Display this help message
help:
	@echo "$(COLOR_BOLD)Project Catalyst - Makefile Commands$(COLOR_RESET)"
	@echo ""
	@echo "$(COLOR_BLUE)Development:$(COLOR_RESET)"
	@echo "  make install-tools    - Install development tools"
	@echo "  make build           - Build all services"
	@echo "  make test            - Run all tests"
	@echo "  make test-coverage   - Run tests with coverage"
	@echo "  make test-integration - Run integration tests"
	@echo "  make test-e2e        - Run end-to-end tests"
	@echo "  make lint            - Run linters"
	@echo "  make fmt             - Format code"
	@echo "  make vet             - Run go vet"
	@echo ""
	@echo "$(COLOR_BLUE)Docker:$(COLOR_RESET)"
	@echo "  make docker-build    - Build all Docker images"
	@echo "  make docker-push     - Push Docker images to registry"
	@echo "  make docker-test     - Run tests in Docker"
	@echo ""
	@echo "$(COLOR_BLUE)Database:$(COLOR_RESET)"
	@echo "  make db-migrate-up   - Run database migrations"
	@echo "  make db-migrate-down - Rollback database migrations"
	@echo "  make db-migrate-create - Create new migration"
	@echo "  make db-seed         - Seed database with test data"
	@echo ""
	@echo "$(COLOR_BLUE)Deployment:$(COLOR_RESET)"
	@echo "  make deploy-dev      - Deploy to development"
	@echo "  make deploy-staging  - Deploy to staging"
	@echo "  make deploy-prod     - Deploy to production"
	@echo ""
	@echo "$(COLOR_BLUE)Utilities:$(COLOR_RESET)"
	@echo "  make clean           - Clean build artifacts"
	@echo "  make proto           - Generate protobuf code"
	@echo "  make mocks           - Generate mocks for testing"
	@echo "  make docs            - Generate documentation"
	@echo "  make security-scan   - Run security scans"

## install-tools: Install required development tools
install-tools:
	@echo "$(COLOR_GREEN)Installing development tools...$(COLOR_RESET)"
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/securego/gosec/v2/cmd/gosec@latest
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest
	go install github.com/vektra/mockery/v2@latest
	go install gotest.tools/gotestsum@latest
	go install github.com/securego/gosec/v2/cmd/gosec@latest
	@echo "$(COLOR_GREEN)Tools installed successfully!$(COLOR_RESET)"

## build: Build all services
build: $(SERVICES)
	@echo "$(COLOR_GREEN)All services built successfully!$(COLOR_RESET)"

$(SERVICES):
	@echo "$(COLOR_BLUE)Building $@...$(COLOR_RESET)"
	cd services/$@ && CGO_ENABLED=0 go build $(BUILD_FLAGS) $(LDFLAGS) -o ../../bin/$@ .

## test: Run all unit tests
test:
	@echo "$(COLOR_BLUE)Running tests...$(COLOR_RESET)"
	@for service in $(SERVICES); do \
		echo "Testing $$service..."; \
		(cd services/$$service && go test -v -race -timeout 5m ./...); \
	done
	@echo "Testing pkg..."
	@(cd pkg && go test -v -race -timeout 5m ./...)

## test-coverage: Run tests with coverage
test-coverage:
	@echo "$(COLOR_BLUE)Running tests with coverage...$(COLOR_RESET)"
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	go tool cover -func=coverage.out | grep total | awk '{print "Total Coverage: " $$3}'

## test-integration: Run integration tests
test-integration:
	@echo "$(COLOR_BLUE)Running integration tests...$(COLOR_RESET)"
	docker compose -f docker-compose.test.yml up -d
	sleep 10
	TEST_ENV=integration go test -v -tags=integration -timeout 10m ./...
	docker compose -f docker-compose.test.yml down -v

## test-e2e: Run end-to-end tests
test-e2e:
	@echo "$(COLOR_BLUE)Running E2E tests...$(COLOR_RESET)"
	docker compose -f docker-compose.test.yml up -d --build
	sleep 10
	cd tests/e2e && go test -v -timeout 15m ./...
	docker compose -f docker-compose.test.yml down -v

## test-load: Run load tests
test-load:
	@echo "$(COLOR_BLUE)Running load tests...$(COLOR_RESET)"
	cd tests/performance && k6 run --vus 100 --duration 5m load-test.js

## lint: Run linters
lint:
	@echo "$(COLOR_BLUE)Running linters...$(COLOR_RESET)"
	$(HOME)/go/bin/golangci-lint run --timeout 10m ./...

## fmt: Format code
fmt:
	@echo "$(COLOR_BLUE)Formatting code...$(COLOR_RESET)"
	go fmt ./...
	gofmt -s -w .
	$(HOME)/go/bin/goimports -w -local github.com/catalyst/vas .

## vet: Run go vet
vet:
	@echo "$(COLOR_BLUE)Running go vet...$(COLOR_RESET)"
	go vet ./...

## security-scan: Run security scans
security-scan:
	@echo "$(COLOR_BLUE)Running security scans...$(COLOR_RESET)"
	$(HOME)/go/bin/gosec -fmt=json -out=gosec-report.json ./...
	# trivy fs --security-checks vuln,config --format json --output trivy-report.json .
	@echo "$(COLOR_GREEN)Security scan complete! Check gosec-report.json$(COLOR_RESET)"

## docker-build: Build all Docker images
docker-build:
	@echo "$(COLOR_BLUE)Building Docker images...$(COLOR_RESET)"
	@for service in $(SERVICES); do \
		echo "$(COLOR_YELLOW)Building $$service...$(COLOR_RESET)"; \
		docker build -t $(DOCKER_REGISTRY)/$(DOCKER_ORG)/$$service:$(VERSION) \
			-t $(DOCKER_REGISTRY)/$(DOCKER_ORG)/$$service:latest \
			-f services/$$service/Dockerfile .; \
	done
	@echo "$(COLOR_GREEN)All images built successfully!$(COLOR_RESET)"

## docker-push: Push Docker images to registry
docker-push:
	@echo "$(COLOR_BLUE)Pushing Docker images...$(COLOR_RESET)"
	@for service in $(SERVICES); do \
		echo "$(COLOR_YELLOW)Pushing $$service...$(COLOR_RESET)"; \
		docker push $(DOCKER_REGISTRY)/$(DOCKER_ORG)/$$service:$(VERSION); \
		docker push $(DOCKER_REGISTRY)/$(DOCKER_ORG)/$$service:latest; \
	done
	@echo "$(COLOR_GREEN)All images pushed successfully!$(COLOR_RESET)"

## docker-test: Run tests in Docker
docker-test:
	@echo "$(COLOR_BLUE)Running tests in Docker...$(COLOR_RESET)"
	docker compose -f docker-compose.test.yml up --abort-on-container-exit
	docker compose -f docker-compose.test.yml down -v

## proto: Generate protobuf code
proto:
	@echo "$(COLOR_BLUE)Generating protobuf code...$(COLOR_RESET)"
	@for service in $(SERVICES); do \
		if [ -d "services/$$service/proto" ]; then \
			echo "$(COLOR_YELLOW)Generating proto for $$service...$(COLOR_RESET)"; \
			protoc --go_out=. --go_opt=paths=source_relative \
				--go-grpc_out=. --go-grpc_opt=paths=source_relative \
				services/$$service/proto/*.proto; \
		fi \
	done
	@echo "$(COLOR_GREEN)Protobuf code generated successfully!$(COLOR_RESET)"

## mocks: Generate mocks for testing
mocks:
	@echo "$(COLOR_BLUE)Generating mocks...$(COLOR_RESET)"
	mockery --all --dir pkg --output pkg/mocks --case underscore
	@echo "$(COLOR_GREEN)Mocks generated successfully!$(COLOR_RESET)"

## db-migrate-up: Run database migrations
db-migrate-up:
	@echo "$(COLOR_BLUE)Running database migrations...$(COLOR_RESET)"
	migrate -path ./migrations -database "$(DATABASE_URL)" up

## db-migrate-down: Rollback database migrations
db-migrate-down:
	@echo "$(COLOR_YELLOW)Rolling back database migrations...$(COLOR_RESET)"
	migrate -path ./migrations -database "$(DATABASE_URL)" down 1

## db-migrate-create: Create new migration
db-migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir ./migrations -seq $$name
	@echo "$(COLOR_GREEN)Migration created!$(COLOR_RESET)"

## db-seed: Seed database with test data
db-seed:
	@echo "$(COLOR_BLUE)Seeding database...$(COLOR_RESET)"
	go run scripts/seed.go

## deploy-dev: Deploy to development
deploy-dev:
	@echo "$(COLOR_BLUE)Deploying to development...$(COLOR_RESET)"
	cd infrastructure/kubernetes && \
	helm upgrade --install catalyst-platform ./catalyst-platform \
		--namespace catalyst-dev \
		--create-namespace \
		--values values-dev.yaml \
		--set global.image.tag=$(VERSION) \
		--wait

## deploy-staging: Deploy to staging
deploy-staging:
	@echo "$(COLOR_BLUE)Deploying to staging...$(COLOR_RESET)"
	cd infrastructure/kubernetes && \
	helm upgrade --install catalyst-platform ./catalyst-platform \
		--namespace catalyst-staging \
		--create-namespace \
		--values values-staging.yaml \
		--set global.image.tag=$(VERSION) \
		--wait

## deploy-prod: Deploy to production
deploy-prod:
	@echo "$(COLOR_YELLOW)Deploying to production...$(COLOR_RESET)"
	@read -p "Are you sure you want to deploy to production? [y/N]: " confirm; \
	if [ "$$confirm" = "y" ] || [ "$$confirm" = "Y" ]; then \
		cd infrastructure/kubernetes && \
		helm upgrade --install catalyst-platform ./catalyst-platform \
			--namespace catalyst-prod \
			--create-namespace \
			--values values-prod.yaml \
			--set global.image.tag=$(VERSION) \
			--wait; \
		echo "$(COLOR_GREEN)Deployment complete!$(COLOR_RESET)"; \
	else \
		echo "$(COLOR_RED)Deployment cancelled$(COLOR_RESET)"; \
	fi

## docs: Generate documentation
docs:
	@echo "$(COLOR_BLUE)Generating documentation...$(COLOR_RESET)"
	go install golang.org/x/tools/cmd/godoc@latest
	@echo "$(COLOR_GREEN)Documentation server: http://localhost:6060$(COLOR_RESET)"
	godoc -http=:6060

## clean: Clean build artifacts
clean:
	@echo "$(COLOR_BLUE)Cleaning build artifacts...$(COLOR_RESET)"
	rm -rf bin/
	rm -rf coverage.out coverage.html
	rm -rf *.log
	rm -rf tmp/
	go clean -cache -testcache -modcache
	@echo "$(COLOR_GREEN)Cleanup complete!$(COLOR_RESET)"

## up: Start all services locally
up:
	@echo "$(COLOR_BLUE)Starting services...$(COLOR_RESET)"
	docker compose up -d
	@echo "$(COLOR_GREEN)Services started!$(COLOR_RESET)"

## down: Stop all services
down:
	@echo "$(COLOR_BLUE)Stopping services...$(COLOR_RESET)"
	docker compose down -v
	@echo "$(COLOR_GREEN)Services stopped!$(COLOR_RESET)"

## logs: View logs from all services
logs:
	docker compose logs -f

## ps: Show running services
ps:
	docker compose ps

.DEFAULT_GOAL := help
