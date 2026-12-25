package genesis

import (
	"errors"

	"galben.org/node/internal/block"
	"galben.org/node/internal/identity"
	"galben.org/node/internal/protocol"
	"galben.org/node/internal/state"
	"galben.org/node/internal/transaction"
)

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

func ValidateGenesisBlock(cfg protocol.NetworkConfig, b *block.Block) error {
	_, err := state.Initial(cfg, b)
	return err
}

func InitializeGenesisState(cfg protocol.NetworkConfig, raw []byte) (*state.View, error) {
	if len(raw) != BlockSize {
		return nil, ErrGenesis
	}
	var b block.Block
	if err := b.UnmarshalBinary(raw); err != nil {
		return nil, err
	}
	return state.Initial(cfg, &b)
}
