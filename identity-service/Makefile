# for local build, setup environment variables from .env
include .env

.PHONY: ensure-mod lint install-tools generate-mocks test run-local

install-tools:
	@echo ">  Installing tools..."
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
	go install github.com/vektra/mockery/v2@latest

generate-mocks:
	@echo ">  Generating mocks..."
	go generate ./...

lint:
	@echo ">  Checking codes..."
	golangci-lint run --config=../apps-ci/.golangci.yml --verbose --output.code-climate.path=stdout | jq -r '.[] | "\(.location.path):\(.location.lines.begin) \(.description)"'

test:
	@echo ">  Running tests..."
	go test -cover -race -v ./...

test-cover:
	@echo ">  Running tests..."
	go test ./... -v -coverpkg=./... -coverprofile tmp/cover.out.tmp
	cat tmp/cover.out.tmp | grep -vE "/mock_|storage/z_|repository/*|.*routes\.go|cmd/[a-z-]+/main\.go|client\.go|server/*" > tmp/cover.out && rm tmp/cover.out.tmp
	go tool cover -func tmp/cover.out && go tool cover -html=tmp/cover.out -o tmp/cover.html

run-local: ensure-mod
	cd cmd && go run main.go

ensure-mod:
	go mod download
	go mod vendor
