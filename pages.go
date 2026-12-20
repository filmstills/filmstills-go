package filmstills

import "context"

// The ...All methods go through every page, one call of your plan per page. Each returns an iterator: with Go 1.23
// or newer, range over it:
//
//	for shot, err := range client.SearchAll(ctx, "empty diner", nil, 100) {
//		if err != nil {
//			return err
//		}
//		fmt.Println(shot.URL)
//	}
//
// maxItems stops after that many items; 0 means no limit. An error ends the iteration.

// SearchAll is Search over every page. The Cursor of options is where it starts.
func (c *Client) SearchAll(ctx context.Context, q string, options *SearchOptions, maxItems int) func(yield func(FoundShot, error) bool) {
	next := copyOf(options)
	return paginate(next.Cursor, maxItems, func(cursor string) ([]FoundShot, *string, error) {
		next.Cursor = cursor
		page, err := c.Search(ctx, q, &next)
		if err != nil {
			return nil, nil, err
		}
		return page.Data, page.NextCursor, nil
	})
}

// LinesAll is Lines over every page.
func (c *Client) LinesAll(ctx context.Context, q string, options *LinesOptions, maxItems int) func(yield func(Line, error) bool) {
	next := copyOf(options)
	return paginate(next.Cursor, maxItems, func(cursor string) ([]Line, *string, error) {
		next.Cursor = cursor
		page, err := c.Lines(ctx, q, &next)
		if err != nil {
			return nil, nil, err
		}
		return page.Data, page.NextCursor, nil
	})
}

// FilmsAll is Films over every page.
func (c *Client) FilmsAll(ctx context.Context, options *FilmsOptions, maxItems int) func(yield func(CatalogFilm, error) bool) {
	next := copyOf(options)
	return paginate(next.Cursor, maxItems, func(cursor string) ([]CatalogFilm, *string, error) {
		next.Cursor = cursor
		page, err := c.Films(ctx, &next)
		if err != nil {
			return nil, nil, err
		}
		return page.Data, page.NextCursor, nil
	})
}

// FilmFramesAll is FilmFrames over every page.
func (c *Client) FilmFramesAll(ctx context.Context, slug string, options *FilmFramesOptions, maxItems int) func(yield func(Shot, error) bool) {
	next := copyOf(options)
	return paginate(next.Cursor, maxItems, func(cursor string) ([]Shot, *string, error) {
		next.Cursor = cursor
		page, err := c.FilmFrames(ctx, slug, &next)
		if err != nil {
			return nil, nil, err
		}
		return page.Data, page.NextCursor, nil
	})
}

// SavedAll is Saved over every page.
func (c *Client) SavedAll(ctx context.Context, options *SavedOptions, maxItems int) func(yield func(SavedShot, error) bool) {
	next := copyOf(options)
	return paginate(next.Cursor, maxItems, func(cursor string) ([]SavedShot, *string, error) {
		next.Cursor = cursor
		page, err := c.Saved(ctx, &next)
		if err != nil {
			return nil, nil, err
		}
		return page.Data, page.NextCursor, nil
	})
}

func copyOf[Options any](options *Options) Options {
	var value Options
	if options != nil {
		value = *options
	}
	return value
}

func paginate[Item any](start string, maxItems int, page func(cursor string) ([]Item, *string, error)) func(yield func(Item, error) bool) {
	return func(yield func(Item, error) bool) {
		cursor, count := start, 0
		for {
			items, next, err := page(cursor)
			if err != nil {
				var zero Item
				yield(zero, err)
				return
			}
			for _, item := range items {
				if !yield(item, nil) {
					return
				}
				count++
				if maxItems > 0 && count >= maxItems {
					return
				}
			}
			if next == nil || *next == "" {
				return
			}
			cursor = *next
		}
	}
}
