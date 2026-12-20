package filmstills_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/filmstills/filmstills-go"
)

func Example() {
	ctx := context.Background()
	client, err := filmstills.New() // reads FILMSTILLS_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	results, err := client.Search(ctx, "neon rain at night", &filmstills.SearchOptions{Shot: "wide", Light: "low_key", Limit: 10})
	if err != nil {
		log.Fatal(err)
	}
	for _, shot := range results.Data {
		fmt.Println(shot.Timecode, shot.URL)
	}
}

func ExampleClient_Lines() {
	ctx := context.Background()
	client, err := filmstills.New()
	if err != nil {
		log.Fatal(err)
	}
	lines, err := client.Lines(ctx, "you're gonna need a bigger boat", nil)
	if err != nil || len(lines.Data) == 0 {
		log.Fatal(err)
	}
	line := lines.Data[0]
	if line.Frame.Placeholder { // no clean shot at that line: nothing to download or cut
		return
	}
	order, err := client.OrderClip(ctx, line.Frame.ID, &filmstills.ClipOptions{Time: &line.Time, End: line.End})
	if err != nil {
		log.Fatal(err)
	}
	clip, err := client.WaitForClip(ctx, order.ID, nil)
	if err != nil {
		log.Fatal(err)
	}
	video, err := client.Download(ctx, *clip.URL)
	if err != nil {
		log.Fatal(err)
	}
	_ = os.WriteFile("line.mp4", video, 0o644)
}

func ExampleClient_SearchAll() {
	ctx := context.Background()
	client, err := filmstills.New()
	if err != nil {
		log.Fatal(err)
	}
	// With Go 1.23 or newer: for shot, err := range client.SearchAll(...)
	client.SearchAll(ctx, "empty diner", nil, 100)(func(shot filmstills.FoundShot, err error) bool {
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(shot.URL)
		return true
	})
}

func ExampleAPIError() {
	client, err := filmstills.New()
	if err != nil {
		log.Fatal(err)
	}
	_, err = client.Search(context.Background(), "neon rain at night", nil)
	var apiErr *filmstills.APIError
	switch {
	case errors.Is(err, filmstills.ErrQuotaExceeded) && errors.As(err, &apiErr):
		fmt.Println("Used up until", apiErr.Details["resets_at"])
	case errors.As(err, &apiErr):
		fmt.Println(apiErr.Status, apiErr.Code, apiErr.Message)
	case err != nil:
		log.Fatal(err)
	}
}
