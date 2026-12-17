# Run the application.
run:
    go run .

# Build the binary.
build:
    go build -o koshka .

# Run all the tests.
test:
    go test ./...

# Cough up a fresh litter box (data/koshka.db) from the upstream cat-alogs.
hairball *catalogs:
    go run ./cmd/hairball {{catalogs}}
