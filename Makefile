VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS = -X github.com/naoyafurudono/plug-nvim/cmd.Version=$(VERSION)

.PHONY: build install clean test

build:
	go build -ldflags "$(LDFLAGS)" -o plug-nvim .

install:
	go install -ldflags "$(LDFLAGS)" .

clean:
	rm -f plug-nvim

test:
	go test ./...
