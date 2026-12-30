# galben-genesis

Creates and validates the first block of a Galben network and initializes its state.

This repository is an internal Go module of the Galben node (`galben.org/node/internal/genesis`).

## Features

- Genesis block creation and validation
- Genesis state initialization

## Network profiles

| Build | Minimum block interval | Genesis issuances | Amount per issuance | Serialized block |
| --- | ---: | ---: | ---: | ---: |
| Mainnet (default) | 300 s | 10 | 100 GLB | 7,972 bytes |
| Testnet (`-tags=testnet`) | 10 s | 1,000 | 1 GLB | 41,632 bytes |

Both profiles issue 1,000 GLB. The profile determines the serialized block size and the required timestamp alignment.

## Creation and startup

The designated network creator calls `CreateGenesisBlock` once at launch. The timestamp must be a multiple of the profile's minimum block interval. The function also requires a nonzero chain ID and a valid signing key. Preserve the original serialized block and distribute its expected hash through trusted network configuration.

The `cmd/genesis` tool in `galben-node` creates and verifies genesis files with this package.

At startup, pass the trusted network configuration and the original bytes to `InitializeGenesisState`. Never regenerate the block at startup or derive the expected hash from the bytes being checked. Use `ValidateGenesisBlock` to validate an already decoded block.

Both functions check the profile, expected hash, timestamp, producer signature, Merkle root and issuances. `InitializeGenesisState` returns the state at height 0, with the complete supply held in the genesis issuances. It returns `ErrGenesis` if the input does not have the exact size for the profile.

## Flow

```text
once, by the network creator:
  chain ID, timestamp, key -> CreateGenesisBlock -> MarshalBinary -> genesis file and hash

at every startup:
  genesis file + trusted NetworkConfig -> InitializeGenesisState -> state.View at height 0
```

## Ports and adapters

| Side | Module | Detail |
| --- | --- | --- |
| Consumer | `galben-node/cmd/genesis` | Command-line adapter for creating and checking the file |
| Consumer | `galben-node`, `galben-ledger` | Load the embedded or external genesis bytes at startup |
| Imported | `galben-block`, `galben-transaction`, `galben-identity` | Build and sign the block |
| Imported | `galben-state` | `state.Initial` validates the block and creates the first view |

The bytes come from the caller. This module does not read files or network settings.

## Example

Save this as `example_test.go` in this directory and run `go test -run Example`.

```go
package genesis_test

import (
	"fmt"

	"galben.org/node/internal/genesis"
	"galben.org/node/internal/identity"
	"galben.org/node/internal/poas/pow"
	"galben.org/node/internal/protocol"
)

func Example() {
	key, err := identity.GenerateKey()
	if err != nil {
		panic(err)
	}
	id := [32]byte{1}

	// The timestamp is a multiple of both block intervals (10 s and 300 s).
	b, err := genesis.CreateGenesisBlock(id, 1_700_000_100, key)
	if err != nil {
		panic(err)
	}
	raw, _ := b.MarshalBinary()

	cfg := protocol.NetworkConfig{
		Mode: protocol.CompiledNetworkMode, ChainID: id, GenesisBlockHash: b.Hash,
		Consensus: protocol.Consensus{BaseDifficulty: 1_000, DifficultyGrowthInterval: pow.DifficultyGrowthInterval},
	}
	view, err := genesis.InitializeGenesisState(cfg, raw)
	fmt.Println(err, view.Height(), len(raw) == genesis.BlockSize)
	// Output:
	// <nil> 0 true
}
```

A real network keeps the hash in its trusted configuration. The example takes it from the new block only because it has just created it.

## Requirements

- Go 1.27.4 or later, as specified in `go.mod`.
- The module versions pinned in `go.mod`, from the module cache or a configured proxy.

## Local workspace

To test against sibling Galben checkouts, run the following from their common parent directory. If a workspace already exists, use `go work use` instead of `go work init` with the same directories.

```sh
go work init ./galben-genesis ./galben-block ./galben-chain ./galben-crypto \
    ./galben-identity ./galben-monetary ./galben-poas-asr ./galben-poas-pos \
    ./galben-poas-pow ./galben-protocol ./galben-state ./galben-storage \
    ./galben-storage-memory ./galben-transaction
```

Keep `go.work` and `go.work.sum` local. Run `go env GOWORK` from this module to check which workspace is active. The workspace does not supply external dependencies such as CIRCL and `golang.org/x/sys`.

## Build

This is a library, so `go build` only checks that it compiles. Build it once for each profile:

```sh
go build ./...
go build -tags=testnet ./...
```

## Testing

Run both profiles from the `galben-genesis` directory:

```sh
go test ./...
go test -tags=testnet ./...
```

## License

Released into the public domain under the Unlicense. See [LICENSE](LICENSE) for details.
