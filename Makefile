.PHONY: build serve clean install binary

# Build the site
build:
	go run ./cmd/build

# Build and serve locally at http://localhost:8080
serve:
	go run ./cmd/build -serve -port 8080

# Clean output directory
clean:
	rm -rf output build

# Install dependencies
install:
	go mod download

# Build the generator binary
binary:
	go build -o build ./cmd/build
