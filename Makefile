stub-py:
	uv run python -m grpc_tools.protoc -I proto \
		--python_out=server_py \
		--grpc_python_out=server_py \
		proto/demo/v1/hello.proto


stub-go:
	protoc -I proto \
		--go_out=client_go --go_opt=paths=source_relative \
		--go-grpc_out=client_go --go-grpc_opt=paths=source_relative \
		proto/demo/v1/hello.proto
