build:
	go build ./...

run:
	go run ./main.go

wasm: export GOOS=js
wasm: export GOARCH=wasm
wasm:
	go build -o docs/main.wasm .
