#!/bin/bash

set -e


ROOT_DIR=$(pwd)

function proto_generate() {

	echo "Generating protobuf..."

	mkdir -p contract/protobuf

	protoc \
		--proto_path=contract/proto \
		--go_out=contract/proto \
		--go_opt=paths=source_relative \
		--go-grpc_out=contract/proto \
		--go-grpc_opt=paths=source_relative \
		$(find contract/proto -name "*.proto")

	echo "Proto generated successfully"
}

function test_all() {

	case $2 in

	"")
		echo "Running all tests..."

		go test ./...
		;;


	user-integrate)

		echo "Running user use-case integration tests..."

    go test ./internal/user/application/... -v

		;;


	user)

		echo "Running user service tests..."

		go test ./internal/user/... -v

		;;


	panel)

		echo "Running panel tests..."

		go test ./internal/panel/... -v

		;;


	*)

		echo "Unknown test target: $2"

		echo "
Available:

user-integrate
user
panel
"

		exit 1

		;;

	esac
}



function run_user_grpc() {

	echo "Starting User gRPC Server..."

	go run ./internal/user/cmd/server

}



function run_user_scheduler() {

	echo "Starting User Scheduler..."

	go run ./internal/user/cmd/scheduler

}



function run_panel() {

	echo "Starting Panel..."

	go run ./internal/panel/cmd/server

}



function build_all() {

	echo "Building services..."

	go build ./internal/user/cmd/server
	go build ./internal/panel/cmd

	echo "Build completed"

}



function swagger() {

	echo "Generating swagger..."

	$(go env GOPATH)/bin/swag init \
	-g internal/panel/cmd/server/main.go \
	-o internal/panel/docs \
	--parseDependency \
	--parseInternal


	echo "Swagger generated"

}



function help() {

	echo "
Usage:

./scripts/dev.sh command


Commands:

proto               Generate protobuf files

test                Run all tests

test user           Run user tests

test user-integrate Run register integration tests

test panel          Run panel tests

user                Run user grpc server

panel               Run panel service

swagger             Generate swagger docs

build               Build services

"

}



case $1 in

test)

	test_all "$@"
	;;


proto)

	proto_generate
	;;


user)

	run_user_grpc
	;;


panel)

	run_panel
	;;


swagger)

	swagger
	;;


build)

	build_all
	;;


all)

	proto_generate

	test_all "$@"

	build_all

	;;


*)

	help
	;;

esac