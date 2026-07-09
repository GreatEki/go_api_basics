build: 
	@go build -o bin/go_api_basics cmd/main.go

test:


run: build
	@./bin/go_api_basics