default: build

build:
	go build -o terraform-provider-orbi .

test:
	go test ./... -count=1

# Acceptance tests hit a real Orbi. Set ORBI_HOST/ORBI_USERNAME/ORBI_PASSWORD.
testacc:
	TF_ACC=1 go test ./... -count=1 -v -timeout 120m

install: build
	go install .

fmt:
	gofmt -w .

# Regenerate registry docs from the provider schema + examples/.
docs:
	go generate ./...

.PHONY: default build test testacc install fmt docs
