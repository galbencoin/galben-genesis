// Package genesis creates the first block of a network and loads its state.
package genesis

import (
	"errors"

	"galben.org/node/internal/block"
	"galben.org/node/internal/identity"
	"galben.org/node/internal/protocol"
	"galben.org/node/internal/state"
	"galben.org/node/internal/transaction"
)

// ErrGenesis reports missing inputs or bytes of the wrong size.
var ErrGenesis = errors.New("missing or invalid original genesis")

// CreateGenesisBlock must only be invoked by the designated network creator.
// Startup always requires the original bytes and never calls this function.
func CreateGenesisBlock(id block.ChainID, timestamp uint64, key *identity.PrivateKey) (*block.Block, error) {
	if id == (block.ChainID{}) || key == nil || !key.Valid() {
		return nil, ErrGenesis
	}
	if err := protocol.BlockInterval(block.MinimumBlockInterval).CheckGenesis(timestamp, timestamp); err != nil {
		return nil, err
	}
	h := block.Header{Version: block.Version, Timestamp: timestamp, ActivationTimestamp: timestamp, PublicKey: key.PublicKey(), TransactionCount: TransactionCount}
	ctx := h.Context(id)
	b := &block.Block{Header: h}
	// Salts must be unique within the block, and so must the identifiers
	// derived from them. Draw again in the unlikely event of a collision.
	salts := make(map[[transaction.GenesisSaltSize]byte]bool)
	ids := make(map[state.ID]bool)
	for len(b.Body) < TransactionCount {
		tx, err := transaction.NewGenesisIssuance()
		if err != nil {
			return nil, err
		}
		hash, err := ctx.Hash(tx)
		if err != nil {
			return nil, err
		}
		if salts[tx.GenesisSalt] || ids[hash] {
			continue
		}
		salts[tx.GenesisSalt], ids[hash] = true, true
		b.Body = append(b.Body, tx)
	}
	root, err := b.Body.MerkleRoot(&ctx)
	if err != nil {
		return nil, err
	}
	b.Header.MerkleRoot = root
	if err := b.Sign(id, key); err != nil {
		return nil, err
	}
	return b, nil
}

// ValidateGenesisBlock checks a decoded genesis block against the trusted
// network configuration.
func ValidateGenesisBlock(cfg protocol.NetworkConfig, b *block.Block) error {
	_, err := state.Initial(cfg, b)
	return err
}

// InitializeGenesisState decodes the original bytes and returns the state at
// height zero.
func InitializeGenesisState(cfg protocol.NetworkConfig, raw []byte) (*state.View, error) {
	// The size is fixed for each profile, so check it before decoding.
	if len(raw) != BlockSize {
		return nil, ErrGenesis
	}
	var b block.Block
	if err := b.UnmarshalBinary(raw); err != nil {
		return nil, err
	}
	return state.Initial(cfg, &b)
}
