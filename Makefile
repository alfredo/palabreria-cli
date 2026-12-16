.PHONY: test release wasm words

# No build paths, git details or debug data, so the same source and Go version
# give the same file on any computer.
BUILD = CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w"

test:
	test -z "$$(gofmt -l .)"
	go vet ./...
	GOOS=js GOARCH=wasm go vet ./cmd/wasm
	go test ./...

define pack
	GOOS=$(1) GOARCH=$(2) $(BUILD) -o release/palabreria ./cmd/palabreria
	tar -czf release/palabreria-$(3).tar.gz -C release palabreria
	shasum -a 256 release/palabreria | sed 's# .*#  palabreria ($(3))#' >> release/programs.txt
	rm release/palabreria
endef

release: wasm
	rm -f release/programs.txt
	$(call pack,darwin,arm64,mac-apple)
	$(call pack,darwin,amd64,mac-intel)
	$(call pack,linux,amd64,linux)
	$(call pack,linux,arm64,linux-arm)
	GOOS=windows GOARCH=amd64 $(BUILD) -o release/palabreria-windows.exe ./cmd/palabreria
	cd release && shasum -a 256 palabreria-* palabreria.wasm > sha256.txt && cat programs.txt >> sha256.txt && rm programs.txt

# The generator that the website runs in the browser.
wasm:
	mkdir -p release
	GOOS=js GOARCH=wasm $(BUILD) -o release/palabreria.wasm ./cmd/wasm

# Rebuilds the word lists from their public sources.
words:
	go run ./tools/wordlists
