.PHONY: new run test lint fmt

PKG := $(if $(DAY),./day$(DAY)/...,./...)

new:
	@test -n "$(DAY)" || (echo "usage: make new DAY=01" && exit 1)
	@test ! -e day$(DAY) || (echo "day$(DAY) already exists" && exit 1)
	cp -r template day$(DAY)

run:
	@test -n "$(DAY)" || (echo "usage: make run DAY=01" && exit 1)
	cd day$(DAY) && go run .

test:
	go test $(PKG)

lint:
	golangci-lint run $(PKG)

fmt:
	golangci-lint fmt $(PKG)
