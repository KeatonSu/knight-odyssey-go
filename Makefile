.PHONY: run test build wasm clean

run:
	go run ./cmd/knightodyssey

test:
	go test -v ./...

build:
	mkdir -p dist
	go build -o dist/knightodyssey ./cmd/knightodyssey

wasm:
	mkdir -p dist/web
	cp web/index.html dist/web/
	rm -f dist/web/wasm_exec.js
	cp -f "$$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/web/wasm_exec.js 2>/dev/null || cp -f "$$(go env GOROOT)/misc/wasm/wasm_exec.js" dist/web/wasm_exec.js
	chmod u+w dist/web/wasm_exec.js
	GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o dist/web/knightodyssey.wasm ./cmd/knightodyssey

clean:
	rm -rf dist knight_odyssey_saves.json knight_odyssey_settings.json
