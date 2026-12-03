ROOT_DIR:=$(shell dirname $(realpath $(firstword $(MAKEFILE_LIST))))

proto: internal/proto/river.proto
	protoc -I=$(ROOT_DIR)/internal/proto \
				 --go_out=$(ROOT_DIR)/internal/proto \
				 --go_opt=module=github.com/kumo-group/river/internal/proto \
				 $(ROOT_DIR)/internal/proto/river.proto

.PHONY: lint
lint:
	golangci-lint run
