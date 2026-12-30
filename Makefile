BINARY := aicommit
PREFIX ?= $(HOME)/.local

.PHONY: build test vet install clean

build:
	go build -trimpath -ldflags="-s -w" -o $(BINARY) ./

test:
	go test ./...

vet:
	go vet ./...

install: build
	install -d $(DESTDIR)$(PREFIX)/bin
	install -m 0755 $(BINARY) $(DESTDIR)$(PREFIX)/bin/$(BINARY)

clean:
	rm -f $(BINARY)
