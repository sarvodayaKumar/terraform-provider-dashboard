.PHONY: build test test-unit test-acc install clean

# Build the provider binary
build:
	go build -o terraform-provider-dashboard

# Run unit tests
test-unit:
	go test ./... -v -count=1

# Run acceptance tests (requiresTF_ACC=1 and test environment)
test-acc:
	if [ -z "$$TF_ACC" ]; then \
		echo "ERROR: TF_ACC environment variable must be set to run acceptance tests"; \
		exit 1; \
	fi
	go test -test.run TestAcc -v -count=1

# Run both unit and acceptance tests
test: test-unit test-acc

# Install the plugin to the local Terraform plugins directory
install: build
	mkdir -p $$HOME/.terraform.d/plugins
	cp terraform-provider-dashboard $$HOME/.terraform.d/plugins/

# Clean build artifacts
clean:
	rm -f terraform-provider-dashboard
	go clean -testcache

# Format code
fmt:
	go fmt ./...

# Vet code
vet:
	go vet ./...

# Generate documentation (requires terraform-plugin-docs)
docs:
	which terraform-plugin-docs || (echo "Installing terraform-plugin-docs..." && go install github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest)
	terraform-plugin-docs -a

# Default target
help:
	@echo "Available targets:"
	@echo "  make build     - Build the provider binary"
	@echo "  make test-unit - Run unit tests"
	@echo "  make test-acc  - Run acceptance tests (requires TF_ACC=1)"
	@echo "  make test      - Run all tests"
	@echo "  make install   - Install plugin to ~/.terraform.d/plugins/"
	@echo "  make clean     - Clean build artifacts"
	@echo "  make fmt       - Format Go code"
	@echo "  make vet       - Run Go vet"
	@echo "  make docs      - Generate documentation"
	@echo "  make help      - Show this help"