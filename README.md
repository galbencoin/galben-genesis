# galben-genesis

Creates and validates the first block of a Galben network and initializes its state.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/genesis`).

## Features

- Genesis block creation and validation
- Genesis state initialization

## Network profiles

| Build | Minimum block interval | Genesis issuances | Amount per issuance |
| --- | ---: | ---: | ---: |
| Mainnet (default) | 300 s | 10 | 100 GLB |
| Testnet (`-tags=testnet`) | 10 s | 1,000 | 1 GLB |

Both profiles issue 1,000 GLB. The profile determines the serialized block size and the required timestamp alignment.

## Creation and startup

The designated network creator calls `CreateGenesisBlock` once at launch. The timestamp must be a multiple of the profile's minimum block interval. Preserve the original serialized block and distribute its expected hash through trusted network configuration.

At startup, pass the trusted network configuration and the original bytes to `InitializeGenesisState`. Never regenerate the block at startup or derive the expected hash from the bytes being checked. Use `ValidateGenesisBlock` to validate an already decoded block.

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- Access to the required Go modules through the module cache or a configured proxy.

## Local workspace

To test against sibling Galben checkouts, run the following from their common parent directory. If a workspace already exists, use `go work use` instead of `go work init` with the same directories.

```sh
go work init ./galben-genesis ./galben-block ./galben-chain ./galben-crypto \
    ./galben-identity ./galben-monetary ./galben-poas-asr ./galben-poas-pos \
    ./galben-poas-pow ./galben-protocol ./galben-state ./galben-storage \
    ./galben-storage-memory ./galben-transaction
```

Keep `go.work` and `go.work.sum` local. Run `go env GOWORK` from this module to check which workspace is active. The workspace does not supply external dependencies such as CIRCL and `golang.org/x/sys`.

## Testing

Run both profiles from the `galben-genesis` directory:

```sh
go test ./...
go test -tags=testnet ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
