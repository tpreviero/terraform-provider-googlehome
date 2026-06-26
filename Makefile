BINARY := terraform-provider-googlehome
INSTALL_DIR := $(HOME)/go/bin

.PHONY: build install test vet fmt clean

build:
	go build -o $(BINARY) .

# Install into $GOBIN (same dir referenced by .terraformrc dev_overrides).
install:
	go install .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

clean:
	rm -f $(BINARY)
