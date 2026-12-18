.PHONY: build test vet race install package clean

VERSION := 0.6.2

build:
	go build -buildvcs=false -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o aqua .

test:
	go test ./...

vet:
	go vet ./...

race:
	go test -race ./...

install: build
	sudo install -m 0755 aqua /usr/local/bin/aqua

package:
	bash ./package-deb.sh

clean:
	rm -f aqua aqua-pm_*.deb
