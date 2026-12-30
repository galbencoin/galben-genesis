// Creation and validation of the genesis block in both profiles.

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
	if err := ValidateGenesisBlock(cfg, b); err != nil {
		t.Fatal(err)
	}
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
}

func TestCreateGenesisBlockInvalidArguments(t *testing.T) {
	sk, err := identity.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	id := block.ChainID{1}
	for _, tc := range []struct {
		name string
		id   block.ChainID
		key  *identity.PrivateKey
	}{
		{"empty chain ID", block.ChainID{}, sk},
		{"nil key", id, nil},
		{"uninitialized key", id, &identity.PrivateKey{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := CreateGenesisBlock(tc.id, block.MinimumBlockInterval, tc.key); err != ErrGenesis {
				t.Fatalf("got %v, want %v", err, ErrGenesis)
			}
		})
	}
}

func TestValidateGenesisBlock(t *testing.T) {
	sk, err := identity.GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	id := block.ChainID{1}
	b, err := CreateGenesisBlock(id, block.MinimumBlockInterval, sk)
	if err != nil {
		t.Fatal(err)
	}
	cfg := protocol.NetworkConfig{Mode: protocol.CompiledNetworkMode, ChainID: id, GenesisBlockHash: b.Hash, Consensus: protocol.Consensus{BaseDifficulty: 1000, DifficultyGrowthInterval: 105120}}
	t.Run("invalid difficulty", func(t *testing.T) {
		invalid := cfg
		invalid.Consensus.BaseDifficulty = 1
		if ValidateGenesisBlock(invalid, b) == nil {
			t.Fatal("accepted invalid difficulty")
		}
	})

	for _, tc := range []struct {
		name   string
		change func(*block.Header)
		want   error
	}{
		{"previous block hash", func(h *block.Header) { h.PreviousBlockHash[0] = 1 }, block.ErrFormat},
		{"first block hash", func(h *block.Header) { h.FirstBlockHash[0] = 1 }, block.ErrFormat},
		{"activity proof", func(h *block.Header) { h.ActivityProof[0] = 1 }, block.ErrFormat},
		{"PoW target", func(h *block.Header) { h.PowTarget[0] = 1 }, block.ErrFormat},
		{"nonce", func(h *block.Header) { h.Nonce[0] = 1 }, block.ErrFormat},
		{"unaligned timestamp", func(h *block.Header) {
			h.Timestamp++
			h.ActivationTimestamp = h.Timestamp
		}, protocol.ErrInvalidGenesisTime},
		{"activation mismatch", func(h *block.Header) { h.ActivationTimestamp += block.MinimumBlockInterval }, protocol.ErrInvalidActivation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := *b
			tc.change(&candidate.Header)
			// Keep the signature and configured hash consistent with the changed header.
			if err := candidate.Sign(id, sk); err != nil {
				t.Fatal(err)
			}
			network := cfg
			network.GenesisBlockHash = candidate.Hash
			if err := ValidateGenesisBlock(network, &candidate); err != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
