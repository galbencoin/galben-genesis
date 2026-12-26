package genesis

import (
	"testing"

	"galben.org/node/internal/block"
	"galben.org/node/internal/identity"
	"galben.org/node/internal/protocol"
)

func TestOriginalGenesis(t *testing.T) {
	sk, err := identity.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	id := block.ChainID{1}
	if _, err := CreateGenesisBlock(id, block.MinimumBlockInterval+1, sk); err == nil {
		t.Fatal("unaligned timestamp")
	}
	b, err := CreateGenesisBlock(id, block.MinimumBlockInterval, sk)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := b.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}

	if len(raw) != BlockSize {
		t.Fatalf("unexpected genesis size: got %d, want %d", len(raw), BlockSize)
	}
	cfg := protocol.NetworkConfig{Mode: protocol.CompiledNetworkMode, ChainID: id, GenesisBlockHash: b.Hash, Consensus: protocol.Consensus{BaseDifficulty: 1000, DifficultyGrowthInterval: 105120}}
	if _, err := InitializeGenesisState(cfg, nil); err == nil {
		t.Fatal("missing original")
	}
	v, err := InitializeGenesisState(cfg, raw)
	if err != nil {
		t.Fatal(err)
	}
	s := v.Supply()
	if s.TotalSupply.Uint64() != TotalAmount || s.RemainingGenesisSupply.Uint64() != TotalAmount || s.CirculatingSupply.Sign() != 0 || v.Work().Sign() != 0 {
		t.Fatal(s)
	}
	ctx := b.Header.Context(id)
	for _, tx := range b.Body {
		hash, err := ctx.Hash(tx)
		if err != nil {
			t.Fatal(err)
		}
		n, ok := v.Reserve(hash)
		if !ok || n.Units().Uint64() != InitialAmount {
			t.Fatal(n)
		}
	}
	raw[len(raw)-1] ^= 1
	if _, err := InitializeGenesisState(cfg, raw); err == nil {
		t.Fatal("invalid signature")
	}
	cfg.GenesisBlockHash[0] ^= 1
	if ValidateGenesisBlock(cfg, b) == nil {
		t.Fatal("wrong network")
	}
	b.Header.Nonce[0] = 1
	if err := b.Sign(id, sk); err != nil {
		t.Fatal(err)
	}
	cfg.GenesisBlockHash = b.Hash
	if ValidateGenesisBlock(cfg, b) == nil {
		t.Fatal("nonzero genesis nonce")
	}
}
