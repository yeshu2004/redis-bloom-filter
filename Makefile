build:	
	@go build -o bin/redis-bloom-filter

run: build
	@./bin/redis-bloom-filter

test:
	@go test -v ./...