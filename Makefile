.PHONY: all server client cpp cpp-deps run-server clean

all: server

server:
	go build -o bin/server ./cmd/server

client:
	go build -o bin/client ./cmd/client

cpp:
	@bash cpp/fetch_deps.sh || echo "warning: could not fetch C++ gRPC deps, building the probe library only (client skipped)"
	mkdir -p cpp/build && cd cpp/build && cmake .. && make

cpp-deps:
	bash cpp/fetch_deps.sh

run-server:
	./bin/server

clean:
	rm -rf bin cpp/build
