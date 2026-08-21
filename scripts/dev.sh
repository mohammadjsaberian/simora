#!/bin/bash

set -e


ROOT_DIR=$(pwd)
function proto_generate() {
	local python="gateway/telegram/venv/bin/python"
	local python_out="gateway/telegram/contract/proto"
	local python_stage
	local proto_files
	local python_common_proto="contract/proto/user/v1/common/common.proto"
	local python_getme_proto="contract/proto/user/v1/getme/getme.proto"
	local python_identity_proto="contract/proto/telegram/v1/user/identity.proto"

	if [[ ! -x "$python" ]]; then
		echo "Telegram virtual environment is missing: $python" >&2
		exit 1
	fi

	proto_files=()
	while IFS= read -r proto_file; do
		proto_files+=("$proto_file")
	done < <(find contract/proto -type f -name '*.proto' | sort)
	if [[ ${#proto_files[@]} -eq 0 ]]; then
		echo "No protobuf sources found under contract/proto" >&2
		exit 1
	fi

	echo "Generating Go protobuf contracts..."
	protoc \
		-I contract/proto \
		--go_out=paths=source_relative:contract/proto \
		--go-grpc_out=paths=source_relative:contract/proto \
		"${proto_files[@]}"

	echo "Generating Python protobuf contracts for Telegram Gateway..."
	rm -rf "$python_out"
	mkdir -p "$python_out"
	python_stage=$(mktemp -d)
	trap 'rm -rf "$python_stage"' RETURN

	# Python's grpc generator derives module imports from source paths. Stage
	# symlinks under a collision-free Python namespace while retaining
	# contract/proto as the only source of .proto definitions. In particular,
	# `telegram` cannot be a top-level generated package because it belongs to
	# python-telegram-bot.
	mkdir -p "$python_stage/user/v1/common"
	ln -s "$ROOT_DIR/$python_common_proto" \
		"$python_stage/user/v1/common/common.proto"
	mkdir -p "$python_stage/user/v1/getme"
	ln -s "$ROOT_DIR/$python_getme_proto" \
		"$python_stage/user/v1/getme/getme.proto"
	mkdir -p "$python_stage/simora_telegram/v1/user"
	ln -s "$ROOT_DIR/$python_identity_proto" \
		"$python_stage/simora_telegram/v1/user/identity.proto"

	"$python" -m grpc_tools.protoc \
		-I "$python_stage" \
		--python_out="$python_out" \
		user/v1/common/common.proto
	"$python" -m grpc_tools.protoc \
		-I "$python_stage" \
		--python_out="$python_out" \
		--grpc_python_out="$python_out" \
		user/v1/getme/getme.proto
	"$python" -m grpc_tools.protoc \
		-I "$python_stage" \
		--python_out="$python_out" \
		--grpc_python_out="$python_out" \
		simora_telegram/v1/user/identity.proto
	find "$python_out" -type d -exec touch '{}/__init__.py' \;

	echo "Protobuf generation completed."
}

function test_all() {

	case $2 in

	"")
		echo "Running all tests..."

		# The integration packages share a PostgreSQL schema and intentionally
		# truncate it between cases, so they must not run concurrently.
		go test -p 1 ./...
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
