BIN     := clockey
PREFIX  ?= /usr/local
DESTDIR ?=
VERSION ?= 1.0.0
GOFLAGS ?= -trimpath -ldflags "-s -w -X main.version=$(VERSION)"

.PHONY: all build install uninstall test vet fmt bench clean

all: build

build:
	go build $(GOFLAGS) -o $(BIN) .

install: build
	install -d $(DESTDIR)$(PREFIX)/bin
	install -m 0755 $(BIN) $(DESTDIR)$(PREFIX)/bin/$(BIN)
	@echo "installed $(DESTDIR)$(PREFIX)/bin/$(BIN)"

uninstall:
	rm -f $(DESTDIR)$(PREFIX)/bin/$(BIN)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w *.go

bench:
	go test -run '^$$' -bench . -benchmem .

clean:
	rm -f $(BIN)
