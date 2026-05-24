package siftingio

import (
	"context"
	"fmt"
	"net/url"
)

// FilersService accesses 13F institutional holdings: /v1/fnd/filers/*.
type FilersService struct{ client *Client }

// HoldingPosition is one position in a 13F-HR filing.
type HoldingPosition struct {
	Issuer       string  `json:"issuer"`
	SecurityType string  `json:"security_type"`
	CUSIP        string  `json:"cusip"`
	ValueUSD     float64 `json:"value_usd"`
	Shares       float64 `json:"shares"`
	SharesType   string  `json:"shares_type"`
	Discretion   string  `json:"discretion"`
}

// Holdings is a 13F filer's latest reported positions. Positions paginate via Meta.
type Holdings struct {
	FilerCIK      string            `json:"filer_cik"`
	FilerName     string            `json:"filer_name,omitempty"`
	Accession     string            `json:"accession"`
	FiledAt       string            `json:"filed_at"`
	PeriodEnd     string            `json:"period_end"`
	TotalValueUSD float64           `json:"total_value_usd"`
	Positions     []HoldingPosition `json:"positions"`
	Meta          ListMeta          `json:"meta"`
}

// Holdings returns the latest 13F-HR positions for an institutional filer.
// The filer argument accepts a CIK (numeric) or a ticker.
func (s *FilersService) Holdings(ctx context.Context, filer string, params *PageParams) (*Holdings, error) {
	var out Holdings
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/filers/%s/holdings", url.PathEscape(filer)), params.values(), &out)
}
