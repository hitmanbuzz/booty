.PHONY: build run test

NAME=booty
SOURCE=cmd/main.go
BUILD_DIR=build

build:
	@go build -o ${BUILD_DIR}/${NAME} ${SOURCE}

run: build
	@./${BUILD_DIR}/${NAME}

test:
	@go test ./internal/
