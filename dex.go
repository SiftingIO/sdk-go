package siftingio

import (
	"context"
	"fmt"
	"net/url"
)

// DexService accesses on-chain wallet portfolios: /v1/fnd/dex/*.
type DexService struct{ client *Client }

// WalletToken is a single token balance in a wallet portfolio.
type WalletToken struct {
	ContractAddress string `json:"contract_address,omitempty"`
	Symbol          string `json:"symbol"`
	Name            string `json:"name"`
	Decimals        int    `json:"decimals"`
	Logo            string `json:"logo,omitempty"`
	RawBalance      string `json:"raw_balance"`
	Balance         string `json:"balance"`
	Native          bool   `json:"native,omitempty"`
}

// WalletPortfolio is a wallet's token holdings on a chain.
type WalletPortfolio struct {
	Chain     string        `json:"chain"`
	Address   string        `json:"address"`
	Tokens    []WalletToken `json:"tokens"`
	Count     int           `json:"count"`
	UpdatedAt int64         `json:"updated_at"` // Unix epoch seconds
}

// Wallet returns the token holdings for a wallet on a chain, e.g.
// Wallet(ctx, "eth", "0x...").
func (s *DexService) Wallet(ctx context.Context, chain, address string) (*WalletPortfolio, error) {
	var out WalletPortfolio
	path := fmt.Sprintf("/v1/fnd/dex/wallet/%s/%s", url.PathEscape(chain), url.PathEscape(address))
	return &out, s.client.get(ctx, path, nil, &out)
}
