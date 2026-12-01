.PHONY: build test vet fmt docs install-local

build:
	go build -o terraform-provider-biznetgiocloud .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l -w .

docs:
	tfplugindocs generate

# Copy binary ke cache lokal untuk dipakai dev_overrides.
install-local: build
	mkdir -p "$(HOME)/.cache/rlwn-infra/provider-bin"
	cp terraform-provider-biznetgiocloud "$(HOME)/.cache/rlwn-infra/provider-bin/terraform-provider-biznetgiocloud"
