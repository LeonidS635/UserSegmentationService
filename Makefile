# ----------
# Tests
# ----------

# Unit-tests

test-unit:
	go test -v ./internal/usecase/validators/... ./internal/usecase/ -count=1

# Integration-tests

test-integration:
	go test -v ./internal/tests/ -count=1

# All

test-all: test-unit test-integration

# --------------
# Docker compose
# --------------

compose-up:
	docker-compose up --build

compose-down:
	docker-compose down