.PHONY: test test-coverage lint build docker-build

SERVICES = api-gateway user-center order-center notification-center data-center process-engine

test:
	@for svc in $(SERVICES); do \
		echo "=== Testing $$svc ===" ; \
		cd services/$$svc && go test -race ./... && cd ../.. ; \
	done

test-coverage:
	@for svc in $(SERVICES); do \
		echo "=== Coverage $$svc ===" ; \
		cd services/$$svc && go test -race -cover ./... && cd ../.. ; \
	done

lint:
	@for svc in $(SERVICES); do \
		echo "=== Linting $$svc ===" ; \
		cd services/$$svc && go vet ./... && cd ../.. ; \
	done

build:
	@for svc in $(SERVICES); do \
		echo "=== Building $$svc ===" ; \
		cd services/$$svc && go build ./cmd/... && cd ../.. ; \
	done

test-frontend:
	cd frontend/pc && npm run test
	cd frontend/h5 && npm run test

docker-build:
	docker-compose -f deploy/docker/docker-compose.yaml build
