run:
	go run ./src
build:
	go build -o ./dist/app ./src
tests:
	go clean -testcache && go test ./test