package siftingio_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	siftingio "github.com/siftingio/sdk-go"
)

func ExampleClient_rest() {
	client := siftingio.New(siftingio.WithAPIKey(os.Getenv("SIFTING_API_KEY")))
	ctx := context.Background()

	trade, err := client.Last.Trade(ctx, "crypto", "BTCUSDT")
	if err != nil {
		var apiErr *siftingio.APIError
		if errors.As(err, &apiErr) {
			log.Fatalf("api error %d %s", apiErr.Status, apiErr.Code)
		}
		log.Fatal(err)
	}
	fmt.Println(trade.Symbol, trade.Price)
}

func ExampleAutoPaginate() {
	client := siftingio.New(siftingio.WithAPIKey(os.Getenv("SIFTING_API_KEY")))
	ctx := context.Background()

	for filing, err := range siftingio.AutoPaginate(ctx,
		func(ctx context.Context, cursor string) ([]siftingio.Filing, string, error) {
			page, err := client.Stocks.Filings(ctx, "AAPL", &siftingio.FilingsParams{Cursor: cursor, Form: "10-K"})
			if err != nil {
				return nil, "", err
			}
			return page.Data, page.Meta.NextCursor, nil
		},
	) {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(filing.Accession, filing.FiledAt)
	}
}

func ExampleSocket() {
	client := siftingio.New(siftingio.WithAPIKey(os.Getenv("SIFTING_API_KEY")))
	ctx := context.Background()

	sock := client.WS()
	sock.OnTick(func(t *siftingio.Tick) { fmt.Println(t.Symbol, t.Price) })
	if err := sock.Connect(ctx); err != nil {
		log.Fatal(err)
	}
	defer sock.Close()

	_ = sock.Subscribe(ctx, siftingio.ProductCEX, "BTCUSDT", "ETHUSDT")
	<-ctx.Done()
}
