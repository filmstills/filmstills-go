//go:build prodcheck && go1.23

// Calls every method against the live API once. Not part of the module's tests: it spends calls of a plan.
//
//	FILMSTILLS_API_KEY=… go run -tags prodcheck ./internal/prodcheck
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/filmstills/filmstills-go"
)

var failed bool

func step(name string, err error, note string) {
	if err != nil {
		failed = true
		fmt.Printf("FAIL %-18s %v\n", name, err)
		return
	}
	fmt.Printf("ok   %-18s %s\n", name, note)
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	c, err := filmstills.New(filmstills.WithUserAgent("filmstills-go-prodcheck/1"))
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	found, err := c.Search(ctx, "neon rain at night", &filmstills.SearchOptions{Shot: "wide", Color: []string{"teal", "orange"}, Limit: 5})
	if err != nil || len(found.Data) == 0 {
		step("Search", fmt.Errorf("%v, %d shots", err, len(found.Data)), "")
		os.Exit(1)
	}
	shot := found.Data[0]
	step("Search", nil, fmt.Sprintf("%d shots, first %s %s, next page %v", len(found.Data), shot.ID, shot.Timecode, found.NextCursor != nil))

	n := 0
	for item, err := range c.SearchAll(ctx, "empty diner", &filmstills.SearchOptions{Limit: 2}, 3) {
		if err != nil {
			step("SearchAll", err, "")
			break
		}
		_ = item
		n++
	}
	step("SearchAll", nil, fmt.Sprintf("%d shots over two pages", n))

	byURL, err := c.SearchByImage(ctx, filmstills.ImageQuery{URL: shot.URL, ImageSearchOptions: filmstills.ImageSearchOptions{Limit: 3}})
	if err == nil {
		step("SearchByImage url", nil, fmt.Sprintf("%d shots, similar_to %q", len(byURL.Data), byURL.SimilarTo))
	} else {
		step("SearchByImage url", err, "")
	}

	small, err := c.Image(ctx, shot.ID, 480)
	step("Image 480", err, "")
	if err == nil {
		file, err := c.Download(ctx, small.URL)
		step("Download 480", err, fmt.Sprintf("%d bytes", len(file)))
		if err == nil {
			byFile, err := c.SearchByImage(ctx, filmstills.ImageQuery{Image: file, ImageSearchOptions: filmstills.ImageSearchOptions{Limit: 3}})
			note := ""
			if err == nil {
				note = fmt.Sprintf("%d shots, first is the same shot: %v", len(byFile.Data), len(byFile.Data) > 0 && byFile.Data[0].ID == shot.ID)
			}
			step("SearchByImage file", err, note)
		}
	}

	big, err := c.Image(ctx, shot.ID, 1280)
	if err == nil {
		file, err := c.Download(ctx, big.URL)
		step("Image+Download 1280", err, fmt.Sprintf("%dx%d %s, %d bytes", big.Width, big.Height, big.Format, len(file)))
	} else {
		step("Image 1280", err, "")
	}

	similar, err := c.Similar(ctx, shot.ID, &filmstills.SimilarOptions{Limit: 3})
	if err == nil {
		step("Similar", nil, fmt.Sprintf("%d shots", len(similar.Data)))
	} else {
		step("Similar", err, "")
	}

	details, err := c.Frame(ctx, shot.ID)
	if err == nil {
		step("Frame", nil, fmt.Sprintf("film %v, shot_seconds set %v, neighbours %v/%v", details.Film != nil, details.ShotSeconds != nil, details.Neighbors.Prev != nil, details.Neighbors.Next != nil))
	} else {
		step("Frame", err, "")
	}

	lines, err := c.Lines(ctx, "you're gonna need a bigger boat", &filmstills.LinesOptions{Limit: 3})
	if err == nil && len(lines.Data) > 0 {
		line := lines.Data[0]
		step("Lines", nil, fmt.Sprintf("%d lines, %q at %s, placeholder %v", len(lines.Data), line.Text, line.Timecode, line.Frame.Placeholder))
		clipShot := line.Frame.ID
		options := &filmstills.ClipOptions{Time: &line.Time, End: line.End}
		if line.Frame.Placeholder {
			clipShot, options = shot.ID, nil
		}
		order, err := c.OrderClip(ctx, clipShot, options)
		step("OrderClip", err, "")
		if err == nil {
			again, err := c.Clip(ctx, order.ID)
			if err == nil {
				step("Clip", nil, "status "+again.Status)
			} else {
				step("Clip", err, "")
			}
			clip, err := c.WaitForClip(ctx, order.ID, &filmstills.WaitOptions{Timeout: 3 * time.Minute})
			if err == nil {
				video, err := c.Download(ctx, *clip.URL)
				step("WaitForClip+Download", err, fmt.Sprintf("%s, %d bytes", clip.Format, len(video)))
			} else {
				step("WaitForClip", err, "")
			}
		}
	} else {
		step("Lines", fmt.Errorf("%v, no lines", err), "")
	}

	films, err := c.Films(ctx, &filmstills.FilmsOptions{Sort: "frames", Limit: 2})
	if err == nil && len(films.Data) > 0 {
		step("Films", nil, fmt.Sprintf("%d films, total %v", len(films.Data), *films.Total))
		slug := films.Data[0].Slug
		film, err := c.Film(ctx, slug)
		if err == nil {
			step("Film", nil, fmt.Sprintf("%s, palette %d colors", slug, len(film.Palette)))
		} else {
			step("Film", err, "")
		}
		frames, err := c.FilmFrames(ctx, slug, &filmstills.FilmFramesOptions{Limit: 2})
		if err == nil {
			step("FilmFrames", nil, fmt.Sprintf("%d shots", len(frames.Data)))
		} else {
			step("FilmFrames", err, "")
		}
	} else {
		step("Films", fmt.Errorf("%v", err), "")
	}
	_, err = c.Film(ctx, "no-such-film-go-sdk-check")
	if errors.Is(err, filmstills.ErrNotFound) {
		step("Film 404", nil, "ErrNotFound")
	} else {
		step("Film 404", fmt.Errorf("want ErrNotFound, got %v", err), "")
	}

	folder, err := c.CreateFolder(ctx, "go sdk check")
	step("CreateFolder", err, "")
	if err == nil {
		renamed, err := c.RenameFolder(ctx, folder.ID, "go sdk check 2")
		if err == nil {
			step("RenameFolder", nil, renamed.Name)
		} else {
			step("RenameFolder", err, "")
		}
		saved, err := c.Save(ctx, shot.ID, []int{folder.ID})
		if err == nil {
			step("Save", nil, fmt.Sprintf("%d folders", len(saved.Folders)))
		} else {
			step("Save", err, "")
		}
		inFolder, err := c.Saved(ctx, &filmstills.SavedOptions{Folder: folder.ID})
		if err == nil {
			step("Saved", nil, fmt.Sprintf("%d in folder, folder %v", inFolder.Total, inFolder.Folder != nil))
		} else {
			step("Saved", err, "")
		}
		_, err = c.RemoveFromFolder(ctx, folder.ID, shot.ID)
		step("RemoveFromFolder", err, "")
		_, err = c.AddToFolder(ctx, folder.ID, shot.ID)
		step("AddToFolder", err, "")
		list, err := c.Folders(ctx)
		step("Folders", err, fmt.Sprintf("%d folders", len(list)))
		count := 0
		for _, err := range c.SavedAll(ctx, nil, 5) {
			if err != nil {
				step("SavedAll", err, "")
				break
			}
			count++
		}
		step("SavedAll", nil, fmt.Sprintf("%d", count))
		removed, err := c.Unsave(ctx, shot.ID)
		if err == nil {
			step("Unsave", nil, fmt.Sprintf("saved %v", removed.Saved))
		} else {
			step("Unsave", err, "")
		}
		deleted, err := c.DeleteFolder(ctx, folder.ID)
		if err == nil {
			step("DeleteFolder", nil, fmt.Sprintf("deleted %v", deleted.Deleted))
		} else {
			step("DeleteFolder", err, "")
		}
	}
	if failed {
		os.Exit(1)
	}
}
