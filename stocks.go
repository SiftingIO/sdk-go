package siftingio

import (
	"context"
	"fmt"
	"net/url"
)

// StocksService accesses US-equity fundamentals and history:
// /v1/fnd/stocks/* and /v1/hist/stocks/*.
type StocksService struct{ client *Client }

// ── Types ─────────────────────────────────────────────────────────────────

// StockSearchResult is one hit from the ticker/company search index.
type StockSearchResult struct {
	Ticker   string `json:"ticker"`
	Name     string `json:"name"`
	CIK      string `json:"cik"`
	Exchange string `json:"exchange,omitempty"`
}

// CompanyProfile is a company profile from SEC submissions metadata.
type CompanyProfile struct {
	Ticker         string   `json:"ticker"`
	CIK            string   `json:"cik"`
	Name           string   `json:"name"`
	Exchanges      []string `json:"exchanges,omitempty"`
	OtherTickers   []string `json:"other_tickers,omitempty"`
	SICCode        string   `json:"sic_code,omitempty"`
	SICDescription string   `json:"sic_description,omitempty"`
	EntityType     string   `json:"entity_type,omitempty"`
	FiscalYearEnd  string   `json:"fiscal_year_end,omitempty"` // MMDD
}

// Filing is a SEC filing summary.
type Filing struct {
	Accession          string `json:"accession"`
	Form               string `json:"form"`
	FiledAt            string `json:"filed_at"`
	PeriodEnd          string `json:"period_end,omitempty"`
	AcceptedAt         string `json:"accepted_at,omitempty"`
	Items              string `json:"items,omitempty"`
	PrimaryDocumentURL string `json:"primary_document_url,omitempty"`
	Description        string `json:"description,omitempty"`
	HasXBRL            bool   `json:"has_xbrl"`
}

// FilingDetail is a single filing's detail, including its document file list.
type FilingDetail struct {
	Filing
	Ticker     string   `json:"ticker"`
	CIK        string   `json:"cik"`
	ArchiveURL string   `json:"archive_url"`
	Files      []string `json:"files,omitempty"`
}

// FilingSection is one extracted text section of a filing.
type FilingSection struct {
	Section string `json:"section"`
	Content string `json:"content"`
}

// FilingSections holds all extracted sections of a filing.
type FilingSections struct {
	Ticker    string          `json:"ticker"`
	CIK       string          `json:"cik"`
	Accession string          `json:"accession"`
	Form      string          `json:"form"`
	FiledAt   string          `json:"filed_at"`
	Sections  []FilingSection `json:"sections"`
}

// FilingSectionDetail is a single section's full text.
type FilingSectionDetail struct {
	Ticker    string `json:"ticker"`
	CIK       string `json:"cik"`
	Accession string `json:"accession"`
	Form      string `json:"form"`
	FiledAt   string `json:"filed_at"`
	Section   string `json:"section"`
	Content   string `json:"content"`
}

// FilingRef is a lightweight reference to a filing.
type FilingRef struct {
	Accession string `json:"accession"`
	Form      string `json:"form"`
	FiledAt   string `json:"filed_at"`
	PeriodEnd string `json:"period_end,omitempty"`
}

// DiffPair is a before/after pair in a section diff.
type DiffPair struct {
	Before string `json:"before"`
	After  string `json:"after"`
}

// SectionDiffStats summarizes a section diff.
type SectionDiffStats struct {
	BeforeParagraphs int `json:"before_paragraphs"`
	AfterParagraphs  int `json:"after_paragraphs"`
	UnchangedCount   int `json:"unchanged_count"`
	AddedCount       int `json:"added_count"`
	RemovedCount     int `json:"removed_count"`
	ModifiedCount    int `json:"modified_count"`
}

// SectionDiff is the diff between two filing sections.
type SectionDiff struct {
	Added    []string         `json:"added"`
	Removed  []string         `json:"removed"`
	Modified []DiffPair       `json:"modified"`
	Stats    SectionDiffStats `json:"stats"`
}

// RiskFactorsDiff is a year-over-year Item 1A comparison between two 10-Ks.
type RiskFactorsDiff struct {
	Ticker   string      `json:"ticker"`
	CIK      string      `json:"cik"`
	Current  FilingRef   `json:"current"`
	Previous FilingRef   `json:"previous"`
	Diff     SectionDiff `json:"diff"`
}

// MetricValue is one XBRL fact: a value for a concept in a period.
type MetricValue struct {
	Value        float64 `json:"value"`
	Unit         string  `json:"unit"`
	PeriodStart  string  `json:"period_start,omitempty"`
	PeriodEnd    string  `json:"period_end,omitempty"`
	FiscalYear   int     `json:"fiscal_year,omitempty"`
	FiscalPeriod string  `json:"fiscal_period,omitempty"`
	Form         string  `json:"form,omitempty"`
	Accession    string  `json:"accession,omitempty"`
	FiledAt      string  `json:"filed_at,omitempty"`
}

// ConceptBlock is a concept and its full reported time series.
type ConceptBlock struct {
	Taxonomy    string        `json:"taxonomy"`
	Concept     string        `json:"concept"`
	Label       string        `json:"label,omitempty"`
	Description string        `json:"description,omitempty"`
	Series      []MetricValue `json:"series"`
}

// Financials is the full XBRL bundle for a company.
type Financials struct {
	Ticker   string         `json:"ticker"`
	CIK      string         `json:"cik"`
	Name     string         `json:"name"`
	Concepts []ConceptBlock `json:"concepts"`
}

// FinancialConcept is a single concept's time series for a company.
type FinancialConcept struct {
	Ticker      string        `json:"ticker"`
	CIK         string        `json:"cik"`
	Taxonomy    string        `json:"taxonomy"`
	Concept     string        `json:"concept"`
	Label       string        `json:"label,omitempty"`
	Description string        `json:"description,omitempty"`
	Series      []MetricValue `json:"series"`
}

// ScreenerRow is one company's value in a cross-sectional screen.
type ScreenerRow struct {
	CIK       string  `json:"cik"`
	Name      string  `json:"name"`
	Value     float64 `json:"value"`
	Unit      string  `json:"unit"`
	PeriodEnd string  `json:"period_end"`
	Accession string  `json:"accession"`
}

// ScreenerResult is one concept/period across many companies.
type ScreenerResult struct {
	Taxonomy string        `json:"taxonomy"`
	Concept  string        `json:"concept"`
	Period   string        `json:"period"`
	Unit     string        `json:"unit"`
	Label    string        `json:"label,omitempty"`
	Rows     []ScreenerRow `json:"rows"`
	Meta     ListMeta      `json:"meta"`
}

// FinancialRatio holds fundamental ratios for one fiscal period. Ratio fields
// are pointers and are nil when not computable.
type FinancialRatio struct {
	FiscalYear      int      `json:"fiscal_year"`
	FiscalPeriod    string   `json:"fiscal_period"`
	PeriodEnd       string   `json:"period_end"`
	Form            string   `json:"form"`
	Accession       string   `json:"accession"`
	GrossMargin     *float64 `json:"gross_margin,omitempty"`
	OperatingMargin *float64 `json:"operating_margin,omitempty"`
	NetMargin       *float64 `json:"net_margin,omitempty"`
	ReturnOnEquity  *float64 `json:"return_on_equity,omitempty"`
	ReturnOnAssets  *float64 `json:"return_on_assets,omitempty"`
	DebtToEquity    *float64 `json:"debt_to_equity,omitempty"`
	CurrentRatio    *float64 `json:"current_ratio,omitempty"`
	QuickRatio      *float64 `json:"quick_ratio,omitempty"`
	AssetTurnover   *float64 `json:"asset_turnover,omitempty"`
	FreeCashFlow    *float64 `json:"free_cash_flow,omitempty"`
	FCFMargin       *float64 `json:"fcf_margin,omitempty"`
}

// Ratios holds the latest ratios plus history (newest first).
type Ratios struct {
	Ticker  string           `json:"ticker"`
	CIK     string           `json:"cik"`
	Latest  *FinancialRatio  `json:"latest,omitempty"`
	History []FinancialRatio `json:"history"`
}

// EventFiling is an 8-K material event or earnings-release filing.
type EventFiling struct {
	Accession          string   `json:"accession"`
	FiledAt            string   `json:"filed_at"`
	AcceptedAt         string   `json:"accepted_at,omitempty"`
	Items              []string `json:"items"`
	PrimaryDocumentURL string   `json:"primary_document_url,omitempty"`
	Description        string   `json:"description,omitempty"`
}

// OwnershipFiling is a Schedule 13D/13G beneficial-ownership filing.
type OwnershipFiling struct {
	Form               string `json:"form"`
	Accession          string `json:"accession"`
	FiledAt            string `json:"filed_at"`
	PrimaryDocumentURL string `json:"primary_document_url,omitempty"`
	Description        string `json:"description,omitempty"`
}

// CompensationFiling is a DEF 14A proxy/compensation filing.
type CompensationFiling struct {
	Form               string `json:"form"`
	Accession          string `json:"accession"`
	FiledAt            string `json:"filed_at"`
	PeriodEnd          string `json:"period_end,omitempty"`
	PrimaryDocumentURL string `json:"primary_document_url,omitempty"`
}

// InsiderTransaction is a Form 3/4/5 insider transaction.
type InsiderTransaction struct {
	Accession              string   `json:"accession"`
	FiledAt                string   `json:"filed_at"`
	Reporter               string   `json:"reporter"`
	ReporterCIK            string   `json:"reporter_cik"`
	Roles                  []string `json:"roles"`
	OfficerTitle           string   `json:"officer_title,omitempty"`
	Security               string   `json:"security"`
	TransactionDate        string   `json:"transaction_date"`
	TransactionCode        string   `json:"transaction_code"`
	TransactionDescription string   `json:"transaction_description"`
	Direction              string   `json:"direction"`
	Shares                 float64  `json:"shares"`
	PricePerShare          float64  `json:"price_per_share,omitempty"`
	NotionalUSD            float64  `json:"notional_usd,omitempty"`
	SharesOwnedAfter       float64  `json:"shares_owned_after"`
	Ownership              string   `json:"ownership"`
	Derivative             bool     `json:"derivative"`
}

// ── Params ────────────────────────────────────────────────────────────────

// SearchParams are query params for Search.
type SearchParams struct {
	Limit int // default 25, max 100
}

// FilingsParams are query params for Filings.
type FilingsParams struct {
	Form   string // comma-separated exact forms, e.g. "10-K,10-Q"
	From   string // YYYY-MM-DD lower bound on filed_at
	To     string // YYYY-MM-DD upper bound
	Cursor string
	Limit  int
}

// PageParams are the common cursor-pagination params.
type PageParams struct {
	Cursor string
	Limit  int
}

func (p *PageParams) values() url.Values {
	q := url.Values{}
	if p != nil {
		setStr(q, "cursor", p.Cursor)
		setInt(q, "limit", p.Limit)
	}
	return q
}

// EventsParams are query params for Events.
type EventsParams struct {
	Item   string // 8-K item code filter, e.g. "2.02"
	Cursor string
	Limit  int
}

// ScreenerParams are query params for Screener.
type ScreenerParams struct {
	Taxonomy string // default "us-gaap"
	Unit     string // default "USD"
	Cursor   string
	Limit    int
}

// ── Methods ───────────────────────────────────────────────────────────────

// Search looks up tickers/companies. GET /v1/fnd/stocks/search.
func (s *StocksService) Search(ctx context.Context, q string, params *SearchParams) (*ListResponse[StockSearchResult], error) {
	query := url.Values{}
	query.Set("q", q)
	if params != nil {
		setInt(query, "limit", params.Limit)
	}
	var out ListResponse[StockSearchResult]
	return &out, s.client.get(ctx, "/v1/fnd/stocks/search", query, &out)
}

// Profile returns a company profile. GET /v1/fnd/stocks/:ticker/profile.
func (s *StocksService) Profile(ctx context.Context, ticker string) (*CompanyProfile, error) {
	var out CompanyProfile
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/stocks/%s/profile", url.PathEscape(ticker)), nil, &out)
}

// Filings lists SEC filings (paginated). GET /v1/fnd/stocks/:ticker/filings.
func (s *StocksService) Filings(ctx context.Context, ticker string, params *FilingsParams) (*ListResponse[Filing], error) {
	q := url.Values{}
	if params != nil {
		setStr(q, "form", params.Form)
		setStr(q, "from", params.From)
		setStr(q, "to", params.To)
		setStr(q, "cursor", params.Cursor)
		setInt(q, "limit", params.Limit)
	}
	var out ListResponse[Filing]
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/stocks/%s/filings", url.PathEscape(ticker)), q, &out)
}

// Filing returns one filing's detail. GET /v1/fnd/stocks/:ticker/filings/:accession.
func (s *StocksService) Filing(ctx context.Context, ticker, accession string) (*FilingDetail, error) {
	var out FilingDetail
	path := fmt.Sprintf("/v1/fnd/stocks/%s/filings/%s", url.PathEscape(ticker), url.PathEscape(accession))
	return &out, s.client.get(ctx, path, nil, &out)
}

// Sections returns all extracted text sections of a filing.
func (s *StocksService) Sections(ctx context.Context, ticker, accession string) (*FilingSections, error) {
	var out FilingSections
	path := fmt.Sprintf("/v1/fnd/stocks/%s/filings/%s/sections", url.PathEscape(ticker), url.PathEscape(accession))
	return &out, s.client.get(ctx, path, nil, &out)
}

// Section returns one extracted section's full text.
func (s *StocksService) Section(ctx context.Context, ticker, accession, section string) (*FilingSectionDetail, error) {
	var out FilingSectionDetail
	path := fmt.Sprintf("/v1/fnd/stocks/%s/filings/%s/sections/%s",
		url.PathEscape(ticker), url.PathEscape(accession), url.PathEscape(section))
	return &out, s.client.get(ctx, path, nil, &out)
}

// RiskFactorsDiff returns the year-over-year Item 1A diff.
func (s *StocksService) RiskFactorsDiff(ctx context.Context, ticker string) (*RiskFactorsDiff, error) {
	var out RiskFactorsDiff
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/stocks/%s/risk-factors-diff", url.PathEscape(ticker)), nil, &out)
}

// Ratios returns fundamental ratios (latest + history).
func (s *StocksService) Ratios(ctx context.Context, ticker string) (*Ratios, error) {
	var out Ratios
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/stocks/%s/ratios", url.PathEscape(ticker)), nil, &out)
}

// Earnings returns earnings-release history (8-K item 2.02), paginated.
func (s *StocksService) Earnings(ctx context.Context, ticker string, params *PageParams) (*ListResponse[EventFiling], error) {
	var out ListResponse[EventFiling]
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/stocks/%s/earnings", url.PathEscape(ticker)), params.values(), &out)
}

// Financials returns the full XBRL bundle. Requires gzip (handled automatically).
func (s *StocksService) Financials(ctx context.Context, ticker string) (*Financials, error) {
	var out Financials
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/stocks/%s/financials", url.PathEscape(ticker)), nil, &out)
}

// FinancialConcept returns one XBRL concept across all periods. Requires gzip.
func (s *StocksService) FinancialConcept(ctx context.Context, ticker, concept, taxonomy string) (*FinancialConcept, error) {
	q := url.Values{}
	setStr(q, "taxonomy", taxonomy)
	var out FinancialConcept
	path := fmt.Sprintf("/v1/fnd/stocks/%s/financials/%s", url.PathEscape(ticker), url.PathEscape(concept))
	return &out, s.client.get(ctx, path, q, &out)
}

// Insiders returns Form 3/4/5 transactions (default limit 10, max 25).
func (s *StocksService) Insiders(ctx context.Context, ticker string, params *PageParams) (*ListResponse[InsiderTransaction], error) {
	var out ListResponse[InsiderTransaction]
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/stocks/%s/insiders", url.PathEscape(ticker)), params.values(), &out)
}

// Ownership returns Schedule 13D/13G filings, paginated.
func (s *StocksService) Ownership(ctx context.Context, ticker string, params *PageParams) (*ListResponse[OwnershipFiling], error) {
	var out ListResponse[OwnershipFiling]
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/stocks/%s/ownership", url.PathEscape(ticker)), params.values(), &out)
}

// Events returns 8-K material events, paginated.
func (s *StocksService) Events(ctx context.Context, ticker string, params *EventsParams) (*ListResponse[EventFiling], error) {
	q := url.Values{}
	if params != nil {
		setStr(q, "item", params.Item)
		setStr(q, "cursor", params.Cursor)
		setInt(q, "limit", params.Limit)
	}
	var out ListResponse[EventFiling]
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/stocks/%s/events", url.PathEscape(ticker)), q, &out)
}

// Compensation returns DEF 14A proxy/compensation filings, paginated.
func (s *StocksService) Compensation(ctx context.Context, ticker string, params *PageParams) (*ListResponse[CompensationFiling], error) {
	var out ListResponse[CompensationFiling]
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/fnd/stocks/%s/compensation", url.PathEscape(ticker)), params.values(), &out)
}

// Screener returns one concept/period across all filers. Requires gzip.
func (s *StocksService) Screener(ctx context.Context, concept, period string, params *ScreenerParams) (*ScreenerResult, error) {
	q := url.Values{}
	if params != nil {
		setStr(q, "taxonomy", params.Taxonomy)
		setStr(q, "unit", params.Unit)
		setStr(q, "cursor", params.Cursor)
		setInt(q, "limit", params.Limit)
	}
	var out ScreenerResult
	path := fmt.Sprintf("/v1/fnd/stocks/screener/%s/%s", url.PathEscape(concept), url.PathEscape(period))
	return &out, s.client.get(ctx, path, q, &out)
}

// Bars returns historical OHLCV bars for a US equity. Requires gzip.
func (s *StocksService) Bars(ctx context.Context, ticker string, params *BarsParams) (*BarsResponse, error) {
	var out BarsResponse
	return &out, s.client.get(ctx, fmt.Sprintf("/v1/hist/stocks/%s/bars", url.PathEscape(ticker)), params.values(), &out)
}
