.PHONY: build clean deps test-unit

build:
	@echo "Building social-context..."
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/bootstrap ./cmd/api
	chmod +x bin/bootstrap
	cd bin && zip bootstrap.zip bootstrap

clean:
	rm -rf bin/
	mkdir -p bin

deps:
	go mod download
	go mod verify

COVERAGE_MIN = 100
include ../scripts/coverage-gate.mk
