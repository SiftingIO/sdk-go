package siftingio

import (
	"context"
	"iter"
)

// AutoPaginate walks every page of a cursor-based endpoint, yielding items one
// at a time and fetching the next page transparently. The fetch closure
// receives the cursor (empty for the first page) and returns the page's items
// plus the next cursor ("" when there are no more pages).
//
//	for filing, err := range siftingio.AutoPaginate(ctx,
//		func(ctx context.Context, cursor string) ([]siftingio.Filing, string, error) {
//			page, err := client.Stocks.Filings(ctx, "AAPL", &siftingio.FilingsParams{Cursor: cursor, Form: "10-K"})
//			if err != nil {
//				return nil, "", err
//			}
//			return page.Data, page.Meta.NextCursor, nil
//		},
//	) {
//		if err != nil {
//			log.Fatal(err)
//		}
//		fmt.Println(filing.Accession)
//	}
func AutoPaginate[T any](
	ctx context.Context,
	fetch func(ctx context.Context, cursor string) (items []T, nextCursor string, err error),
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		cursor := ""
		for {
			items, next, err := fetch(ctx, cursor)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
			}
			if next == "" {
				return
			}
			cursor = next
		}
	}
}

// CollectAll gathers every page of a cursor-based endpoint into a single slice.
// Mind the memory cost on large result sets; prefer AutoPaginate to stream.
func CollectAll[T any](
	ctx context.Context,
	fetch func(ctx context.Context, cursor string) (items []T, nextCursor string, err error),
) ([]T, error) {
	var out []T
	for item, err := range AutoPaginate(ctx, fetch) {
		if err != nil {
			return out, err
		}
		out = append(out, item)
	}
	return out, nil
}
