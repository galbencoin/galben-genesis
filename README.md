# galben-genesis

Creates and validates the first block of a Galben network and initializes its state.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/genesis`).

## Features

- Genesis block creation and validation
- Genesis state initialization

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The related Galben modules in sibling directories, using the shared Go workspace.

## Testing

Run from this repository directory:

```sh
go test ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
