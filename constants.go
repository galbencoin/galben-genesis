package genesis

import (
	"galben.org/node/internal/block"
	"galben.org/node/internal/monetary"
	"galben.org/node/internal/transaction"
)

// Values of the genesis block for the compiled build profile.
const (
	// Genesis height and equal issuances in minimum units.
	Height           = 0
	TotalAmount      = monetary.GenesisTotalAmount
	TransactionCount = monetary.GenesisTransactionCount
	InitialAmount    = monetary.GenesisInitialAmount

	// Serialized genesis block size in bytes.
	BlockSize = block.FixedSize + TransactionCount*transaction.GenesisIssuanceSize
)
