PREFIX ?= /usr/local
BINARY := faws

.PHONY: all build install

all: build

build:
	mkdir -p bin
	go build -v -o bin/$(BINARY) github.com/faws-vcs/faws
	
go-install:
	go install -v github.com/faws-vcs/faws

install:
	install -m 755 bin/$(BINARY) $(PREFIX)/bin/$(BINARY)
