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

# Record the preview GIFs (koshka.gif and coats.gif) from koshka.tape and coats.tape.
gif:
    go build -o koshka .
    PATH="$PWD:$PATH" vhs koshka.tape
    PATH="$PWD:$PATH" vhs coats.tape
    rm koshka
