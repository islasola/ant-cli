.PHONY: build install clean

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "0.1.0")

build:
	go build -ldflags "-X main.version=$(VERSION)" -o bin/ant ./cmd/ant

install: build
	cp bin/ant /usr/local/bin/ant

clean:
	rm -rf bin/
