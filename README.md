# filmstills for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/filmstills/filmstills-go.svg)](https://pkg.go.dev/github.com/filmstills/filmstills-go)

Official Go client for the [filmstills](https://filmstills.io/?utm_source=go) API: search reference shots from real films by description, by image or by a line of dialogue, and get stills and short clips.

```bash
go get github.com/filmstills/filmstills-go
```

Go 1.22 or newer, no dependencies. Create an API key at [filmstills.io/account/api](https://filmstills.io/account/api?utm_source=go); the free plan includes the API.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/filmstills/filmstills-go"
)

func main() {
	ctx := context.Background()
	client, err := filmstills.New() // reads FILMSTILLS_API_KEY, or pass filmstills.WithAPIKey("fs_…")
	if err != nil {
		log.Fatal(err)
	}

	results, err := client.Search(ctx, "neon rain at night", &filmstills.SearchOptions{Shot: "wide", Light: "low_key", Limit: 10})
	if err != nil {
		log.Fatal(err)
	}
	for _, shot := range results.Data {
		if shot.Film != nil && shot.Film.Title != nil {
			fmt.Print(*shot.Film.Title, " ")
		}
		fmt.Println(shot.Timecode, shot.URL)
	}

	// Save the first one, 1280 px wide
	link, err := client.Image(ctx, results.Data[0].ID, 1280)
	if err != nil {
		log.Fatal(err)
	}
	file, err := client.Download(ctx, link.URL)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("shot.webp", file, 0o644); err != nil {
		log.Fatal(err)
	}
}
```

Describe in English what one frame shows: people, objects, place, light, framing.

Fields the API may leave empty (`null`) are pointers, such as `Title *string`; check them for `nil`. Options left at their zero value are not sent.

## More

```go
// By image: a file or a public link
image, _ := os.ReadFile("reference.jpg")
client.SearchByImage(ctx, filmstills.ImageQuery{Image: image, ImageSearchOptions: filmstills.ImageSearchOptions{Limit: 20}})
client.SearchByImage(ctx, filmstills.ImageQuery{URL: "https://example.com/reference.jpg"})

// By a line of dialogue, with a clip of the whole line
lines, _ := client.Lines(ctx, "you're gonna need a bigger boat", nil)
line := lines.Data[0]
if line.Frame.Placeholder { // no clean shot at that line: nothing to download or cut
	fmt.Println("No shot at", line.Timecode)
} else {
	order, _ := client.OrderClip(ctx, line.Frame.ID, &filmstills.ClipOptions{Time: &line.Time, End: line.End})
	clip, _ := client.WaitForClip(ctx, order.ID, nil)
	video, _ := client.Download(ctx, *clip.URL)
	os.WriteFile("line.mp4", video, 0o644)
}

// More like this shot
client.Similar(ctx, "1RNJ47E65GH2BH8VGS9ZM5H3BV", nil)

// Films
client.Film(ctx, "blade-runner-2049-2017")
client.FilmFrames(ctx, "blade-runner-2049-2017", nil)

// Who is in the shot: a box for each face, the actor and the character
shot, _ := client.Frame(ctx, "1RNJ47E65GH2BH8VGS9ZM5H3BV", &filmstills.FrameOptions{Names: true})
for _, face := range shot.People {
	if face.Person != nil {
		fmt.Println(face.Box, face.Person.Name)
	}
}

// Only shots with an actor (Pro ×10)
client.Search(ctx, "close-up, neon light", &filmstills.SearchOptions{Actor: "ryan-gosling"})
client.FilmFrames(ctx, "blade-runner-2049-2017", &filmstills.FilmFramesOptions{Actor: "ryan-gosling"})

// Every page, one by one (each page is one call of your plan); range over a function needs Go 1.23
for shot, err := range client.SearchAll(ctx, "empty diner", nil, 100) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(shot.URL)
}

// Your saved shots
folder, _ := client.CreateFolder(ctx, "Neon nights")
client.Save(ctx, "1RNJ47E65GH2BH8VGS9ZM5H3BV", []int{folder.ID})
```

`SearchAll`, `LinesAll`, `FilmsAll`, `FilmFramesAll` and `SavedAll` go through every page. Answers have the fields of the [API reference](https://filmstills.io/docs/api?utm_source=go). Every method takes a `context.Context`, so a request can be cancelled.

## Errors

```go
results, err := client.Search(ctx, "neon rain at night", nil)
var apiErr *filmstills.APIError
switch {
case errors.Is(err, filmstills.ErrQuotaExceeded) && errors.As(err, &apiErr):
	fmt.Println("Used up until", apiErr.Details["resets_at"])
case errors.As(err, &apiErr):
	fmt.Println(apiErr.Status, apiErr.Code, apiErr.Message)
case err != nil:
	log.Fatal(err)
}
```

| Check | When |
|---|---|
| `errors.Is(err, filmstills.ErrInvalidRequest)` | 400, 409, 422: something in the request is wrong |
| `errors.Is(err, filmstills.ErrAuthentication)` | 401: no key, or a wrong one |
| `errors.Is(err, filmstills.ErrPermissionDenied)` | 403 |
| `errors.Is(err, filmstills.ErrNotFound)` | 404, 410: no such shot, film, clip or folder |
| `errors.Is(err, filmstills.ErrRateLimit)` | 429: too many requests |
| `errors.Is(err, filmstills.ErrQuotaExceeded)` | 429: your plan is used up for now (also an `ErrRateLimit`) |
| `errors.Is(err, filmstills.ErrServer)` | 5xx |
| `*filmstills.ConnectionError` | no answer |
| `*filmstills.ClipError` | a clip failed or was not ready in time |

Every answer of the API with an error is an `*filmstills.APIError`: `Code` is stable and meant for programs, `Message` is for people. When the API is busy or the connection breaks, the client tries again, twice by default: `filmstills.WithMaxRetries(0)` turns this off.

## Settings

```go
client, err := filmstills.New(
	filmstills.WithAPIKey(os.Getenv("MY_KEY")),
	filmstills.WithTimeout(10*time.Second),     // one answer, default 30 s
	filmstills.WithMaxRetries(3),               // default 2
	filmstills.WithHTTPClient(myHTTPClient),    // proxies, tracing
	filmstills.WithUserAgent("my-package/1.0"), // a package built on this client names itself
)
```

Keep the key on your server: anyone who opens a web page or an app can read a key inside it.

## Limits

Calls, searches, downloads and clips count against [your plan](https://filmstills.io/pricing?utm_source=go). The API takes up to 60 requests a minute and up to 3 searches at a time.

## Other ways in

- [filmstills for Python](https://github.com/filmstills/filmstills-python)
- [filmstills for JavaScript and TypeScript](https://github.com/filmstills/filmstills-js)
- [filmstills for PHP and Laravel](https://github.com/filmstills/filmstills-php)
- [MCP server](https://filmstills.io/api?utm_source=go) for Claude, ChatGPT, Cursor and other assistants

## License

MIT, for this client. Film stills belong to their rights holders; see the [terms](https://filmstills.io/terms?utm_source=go).
