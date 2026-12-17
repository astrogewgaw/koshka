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

# Record the preview GIF (koshka.gif) from koshka.tape.
gif:
    go build -o koshka .
    PATH="$PWD:$PATH" vhs koshka.tape
    rm koshka
