// Code generated from openapi.json by internal/gen; DO NOT EDIT.

package filmstills

import (
	"strconv"
	"strings"
)

// APIVersion is the version of the API description this client was made from.
const APIVersion = "1.9.0"

// SearchOptions narrow Client.Search.
type SearchOptions struct {
	// Shot size, by faces in the frame. One of: closeup, medium, wide.
	Shot string `json:"shot,omitempty"`
	// low_key — dark, high_key — bright. One of: low_key, normal, high_key.
	Light string `json:"light,omitempty"`
	// Color in the shot: red, orange, yellow, green, teal, blue, purple, pink or brown — or two joined by a comma ("teal,orange"), and the shot has both. bw — black and white (almost no color), alone. The whole catalog is searched in that color; only shots close enough to the query come back, so a rare color with a narrow query can still return few. Two colors are sent joined by a comma.
	Color []string `json:"color,omitempty"`
	// Exactly this many faces in the frame (3+ — three or more). A strict filter: set it only when the number of people matters. One of: 0, 1, 2, 3+.
	Faces string `json:"faces,omitempty"`
	// Aspect ratio. One of: 1.33, 1.66, 1.78, 1.85, 2.0, 2.39.
	Aspect string `json:"aspect,omitempty"`
	// film — live action, animation — animated, series — TV series of both kinds. One of: film, animation, series.
	Kind string `json:"kind,omitempty"`
	// Decade of release, 1930 … 2020. One of: 1930, 1940, 1950, 1960, 1970, 1980, 1990, 2000, 2010, 2020.
	Decade string `json:"decade,omitempty"`
	// Film slug: search inside one film.
	Film string `json:"film,omitempty"`
	// Only shots with this actor in them; with film — only their shots in that film. Name or slug: ryan-gosling. Pro ×10 only, otherwise 403 actor_filter_not_in_plan. Each new actor + film pair counts once in the daily limit of actor names; when it ends, shots of new pairs are left out and actor_note says how many.
	Actor string `json:"actor,omitempty"`
	// Results per page, 1–60. Default 40.
	Limit int `json:"limit,omitempty"`
	// next_cursor from the previous page.
	Cursor string `json:"cursor,omitempty"`
}

func (o *SearchOptions) pairs() []pair {
	if o == nil {
		return nil
	}
	var p []pair
	if o.Shot != "" {
		p = append(p, pair{"shot", o.Shot})
	}
	if o.Light != "" {
		p = append(p, pair{"light", o.Light})
	}
	if len(o.Color) > 0 {
		p = append(p, pair{"color", strings.Join(o.Color, ",")})
	}
	if o.Faces != "" {
		p = append(p, pair{"faces", o.Faces})
	}
	if o.Aspect != "" {
		p = append(p, pair{"aspect", o.Aspect})
	}
	if o.Kind != "" {
		p = append(p, pair{"kind", o.Kind})
	}
	if o.Decade != "" {
		p = append(p, pair{"decade", o.Decade})
	}
	if o.Film != "" {
		p = append(p, pair{"film", o.Film})
	}
	if o.Actor != "" {
		p = append(p, pair{"actor", o.Actor})
	}
	if o.Limit != 0 {
		p = append(p, pair{"limit", strconv.Itoa(o.Limit)})
	}
	if o.Cursor != "" {
		p = append(p, pair{"cursor", o.Cursor})
	}
	return p
}

// ImageSearchOptions narrow Client.SearchByImage.
type ImageSearchOptions struct {
	// Shot size, by faces in the frame. One of: closeup, medium, wide.
	Shot string `json:"shot,omitempty"`
	// low_key — dark, high_key — bright. One of: low_key, normal, high_key.
	Light string `json:"light,omitempty"`
	// Color in the shot: red, orange, yellow, green, teal, blue, purple, pink or brown — or two joined by a comma ("teal,orange"), and the shot has both. bw — black and white (almost no color), alone. The whole catalog is searched in that color; only shots close enough to the query come back, so a rare color with a narrow query can still return few. Two colors are sent joined by a comma.
	Color []string `json:"color,omitempty"`
	// Exactly this many faces in the frame (3+ — three or more). A strict filter: set it only when the number of people matters. One of: 0, 1, 2, 3+.
	Faces string `json:"faces,omitempty"`
	// Aspect ratio. One of: 1.33, 1.66, 1.78, 1.85, 2.0, 2.39.
	Aspect string `json:"aspect,omitempty"`
	// film — live action, animation — animated, series — TV series of both kinds. One of: film, animation, series.
	Kind string `json:"kind,omitempty"`
	// Decade of release, 1930 … 2020. One of: 1930, 1940, 1950, 1960, 1970, 1980, 1990, 2000, 2010, 2020.
	Decade string `json:"decade,omitempty"`
	// Film slug: search inside one film.
	Film string `json:"film,omitempty"`
	// 1–120. Default 40.
	Limit int `json:"limit,omitempty"`
}

func (o *ImageSearchOptions) pairs() []pair {
	if o == nil {
		return nil
	}
	var p []pair
	if o.Shot != "" {
		p = append(p, pair{"shot", o.Shot})
	}
	if o.Light != "" {
		p = append(p, pair{"light", o.Light})
	}
	if len(o.Color) > 0 {
		p = append(p, pair{"color", strings.Join(o.Color, ",")})
	}
	if o.Faces != "" {
		p = append(p, pair{"faces", o.Faces})
	}
	if o.Aspect != "" {
		p = append(p, pair{"aspect", o.Aspect})
	}
	if o.Kind != "" {
		p = append(p, pair{"kind", o.Kind})
	}
	if o.Decade != "" {
		p = append(p, pair{"decade", o.Decade})
	}
	if o.Film != "" {
		p = append(p, pair{"film", o.Film})
	}
	if o.Limit != 0 {
		p = append(p, pair{"limit", strconv.Itoa(o.Limit)})
	}
	return p
}

// LinesOptions narrow Client.Lines.
type LinesOptions struct {
	// Film slug: search inside one film.
	Film string `json:"film,omitempty"`
	// Results per page, 1–50. Default 20.
	Limit int `json:"limit,omitempty"`
	// next_cursor from the previous page.
	Cursor string `json:"cursor,omitempty"`
}

func (o *LinesOptions) pairs() []pair {
	if o == nil {
		return nil
	}
	var p []pair
	if o.Film != "" {
		p = append(p, pair{"film", o.Film})
	}
	if o.Limit != 0 {
		p = append(p, pair{"limit", strconv.Itoa(o.Limit)})
	}
	if o.Cursor != "" {
		p = append(p, pair{"cursor", o.Cursor})
	}
	return p
}

// SimilarOptions narrow Client.Similar.
type SimilarOptions struct {
	// Shot size, by faces in the frame. One of: closeup, medium, wide.
	Shot string `json:"shot,omitempty"`
	// low_key — dark, high_key — bright. One of: low_key, normal, high_key.
	Light string `json:"light,omitempty"`
	// Color in the shot: red, orange, yellow, green, teal, blue, purple, pink or brown — or two joined by a comma ("teal,orange"), and the shot has both. bw — black and white (almost no color), alone. The whole catalog is searched in that color; only shots close enough to the query come back, so a rare color with a narrow query can still return few. Two colors are sent joined by a comma.
	Color []string `json:"color,omitempty"`
	// Exactly this many faces in the frame (3+ — three or more). A strict filter: set it only when the number of people matters. One of: 0, 1, 2, 3+.
	Faces string `json:"faces,omitempty"`
	// Aspect ratio. One of: 1.33, 1.66, 1.78, 1.85, 2.0, 2.39.
	Aspect string `json:"aspect,omitempty"`
	// film — live action, animation — animated, series — TV series of both kinds. One of: film, animation, series.
	Kind string `json:"kind,omitempty"`
	// Decade of release, 1930 … 2020. One of: 1930, 1940, 1950, 1960, 1970, 1980, 1990, 2000, 2010, 2020.
	Decade string `json:"decade,omitempty"`
	// Film slug: search inside one film.
	Film string `json:"film,omitempty"`
	// Results, 1–60. Default 24.
	Limit int `json:"limit,omitempty"`
}

func (o *SimilarOptions) pairs() []pair {
	if o == nil {
		return nil
	}
	var p []pair
	if o.Shot != "" {
		p = append(p, pair{"shot", o.Shot})
	}
	if o.Light != "" {
		p = append(p, pair{"light", o.Light})
	}
	if len(o.Color) > 0 {
		p = append(p, pair{"color", strings.Join(o.Color, ",")})
	}
	if o.Faces != "" {
		p = append(p, pair{"faces", o.Faces})
	}
	if o.Aspect != "" {
		p = append(p, pair{"aspect", o.Aspect})
	}
	if o.Kind != "" {
		p = append(p, pair{"kind", o.Kind})
	}
	if o.Decade != "" {
		p = append(p, pair{"decade", o.Decade})
	}
	if o.Film != "" {
		p = append(p, pair{"film", o.Film})
	}
	if o.Limit != 0 {
		p = append(p, pair{"limit", strconv.Itoa(o.Limit)})
	}
	return p
}

// FrameOptions ask Client.Frame for the people in the shot.
type FrameOptions struct {
	// Set to 1 to add people: where each face is — box (fractions of the image: x, y, w, h) and named (whether we know the name). No limit besides the call itself.
	Faces bool `json:"faces,omitempty"`
	// Set to 1 to add people with names: person (the actor) and character for each face. A daily limit of new actors per film: past it the boxes still come, person is null with named true, and people_note says so.
	Names bool `json:"names,omitempty"`
}

func (o *FrameOptions) pairs() []pair {
	if o == nil {
		return nil
	}
	var p []pair
	if o.Faces {
		p = append(p, pair{"faces", strconv.FormatBool(o.Faces)})
	}
	if o.Names {
		p = append(p, pair{"names", strconv.FormatBool(o.Names)})
	}
	return p
}

// ClipOptions shape the clip of Client.OrderClip.
type ClipOptions struct {
	// mp4 (best for editing), gif or webm. One of: mp4, gif, webm.
	Format string `json:"format,omitempty"`
	// Start of a line in seconds, from GET /lines (with end).
	Time *float64 `json:"time,omitempty"`
	// End of the line in seconds, from GET /lines (with time).
	End *float64 `json:"end,omitempty"`
}

func (o *ClipOptions) pairs() []pair {
	if o == nil {
		return nil
	}
	var p []pair
	if o.Format != "" {
		p = append(p, pair{"format", o.Format})
	}
	if o.Time != nil {
		p = append(p, pair{"time", strconv.FormatFloat(*o.Time, 'f', -1, 64)})
	}
	if o.End != nil {
		p = append(p, pair{"end", strconv.FormatFloat(*o.End, 'f', -1, 64)})
	}
	return p
}

// FilmsOptions narrow and order Client.Films.
type FilmsOptions struct {
	// First letter of the English title without "The", "A", "An": A–Z, or # for digits and other.
	Letter string `json:"letter,omitempty"`
	// 1900 … 2020.
	Decade int `json:"decade,omitempty"`
	// film — live action, animation — animated, series — TV series of both kinds (a series is in film or animation too). One of: film, animation, series.
	Kind string `json:"kind,omitempty"`
	// title (default), frames (most shots first) or year (newest first). One of: title, frames, year.
	Sort string `json:"sort,omitempty"`
	// Results per page, 1–100. Default 50.
	Limit int `json:"limit,omitempty"`
	// next_cursor from the previous page; use the same filters.
	Cursor string `json:"cursor,omitempty"`
}

func (o *FilmsOptions) pairs() []pair {
	if o == nil {
		return nil
	}
	var p []pair
	if o.Letter != "" {
		p = append(p, pair{"letter", o.Letter})
	}
	if o.Decade != 0 {
		p = append(p, pair{"decade", strconv.Itoa(o.Decade)})
	}
	if o.Kind != "" {
		p = append(p, pair{"kind", o.Kind})
	}
	if o.Sort != "" {
		p = append(p, pair{"sort", o.Sort})
	}
	if o.Limit != 0 {
		p = append(p, pair{"limit", strconv.Itoa(o.Limit)})
	}
	if o.Cursor != "" {
		p = append(p, pair{"cursor", o.Cursor})
	}
	return p
}

// FilmFramesOptions page Client.FilmFrames.
type FilmFramesOptions struct {
	// All shots of this actor in the film, in story order, instead of the best shots; total says how many. Name or slug: ryan-gosling. Pro ×10 only, otherwise 403 actor_filter_not_in_plan. Each new actor + film pair counts once in the daily limit of actor names; when it ends, shots of new pairs are left out and actor_note says how many.
	Actor string `json:"actor,omitempty"`
	// Results per page, 1–100. Default 24.
	Limit int `json:"limit,omitempty"`
	// next_cursor from the previous page.
	Cursor string `json:"cursor,omitempty"`
}

func (o *FilmFramesOptions) pairs() []pair {
	if o == nil {
		return nil
	}
	var p []pair
	if o.Actor != "" {
		p = append(p, pair{"actor", o.Actor})
	}
	if o.Limit != 0 {
		p = append(p, pair{"limit", strconv.Itoa(o.Limit)})
	}
	if o.Cursor != "" {
		p = append(p, pair{"cursor", o.Cursor})
	}
	return p
}

// SavedOptions narrow Client.Saved.
type SavedOptions struct {
	// Folder id: only this folder.
	Folder int `json:"folder,omitempty"`
	// Results per page, 1–100. Default 50.
	Limit int `json:"limit,omitempty"`
	// next_cursor from the previous page.
	Cursor string `json:"cursor,omitempty"`
}

func (o *SavedOptions) pairs() []pair {
	if o == nil {
		return nil
	}
	var p []pair
	if o.Folder != 0 {
		p = append(p, pair{"folder", strconv.Itoa(o.Folder)})
	}
	if o.Limit != 0 {
		p = append(p, pair{"limit", strconv.Itoa(o.Limit)})
	}
	if o.Cursor != "" {
		p = append(p, pair{"cursor", o.Cursor})
	}
	return p
}

// Episode is a part of an answer of the API.
type Episode struct {
	Season  int `json:"season"`
	Episode int `json:"episode"`
}

// ShotFilm is a part of an answer of the API.
type ShotFilm struct {
	ID string `json:"id"`
	// Use it in /films/{slug} and in the film filter. Can change when a title is corrected; the old slug keeps working.
	Slug string `json:"slug"`
	// English title.
	Title            *string  `json:"title"`
	OriginalTitle    *string  `json:"original_title"`
	Year             *int     `json:"year"`
	Directors        []string `json:"directors"`
	Cinematographers []string `json:"cinematographers"`
	// Film page on filmstills.io.
	URL string `json:"url"`
}

// Shot is a part of an answer of the API.
type Shot struct {
	// 26 characters.
	ID string `json:"id"`
	// Second of the film (of the episode, in a series).
	Time float64 `json:"time"`
	// HH:MM:SS.
	Timecode string   `json:"timecode"`
	Episode  *Episode `json:"episode"`
	Width    int      `json:"width"`
	// Without letterbox bars.
	Height int     `json:"height"`
	Aspect float64 `json:"aspect"`
	// One of: closeup, medium, wide, unknown; new values may come.
	Shot string `json:"shot"`
	// One of: low_key, normal, high_key, unknown; new values may come.
	Light string `json:"light"`
	// null — not computed yet. One of: red, orange, yellow, green, teal, blue, purple, pink, brown, bw; new values may come.
	Colors []string `json:"colors"`
	// 0–9, where 9 is nine or more.
	Faces int `json:"faces"`
	// Whether the shot has video: a preview and clips.
	HasPreview bool `json:"has_preview"`
	// Shot page on filmstills.io.
	URL string `json:"url"`
	// 480 px WebP. Signed, works for 30 to 31 days in a browser and for at least 24 hours in scripts and on servers: keep the id and ask again, not the link.
	ThumbnailURL string `json:"thumbnail_url"`
	// Silent mp4. Signed like thumbnail_url; null without video.
	PreviewURL *string `json:"preview_url"`
	// Filled only in GET /frames/{id}.
	ShotSeconds *float64 `json:"shot_seconds"`
	// Filled only in GET /frames/{id}.
	ClipSeconds *float64  `json:"clip_seconds"`
	Film        *ShotFilm `json:"film"`
	// Only in GET /lines, always true there: no clean shot at that line, thumbnail_url is a card with the timecode and id opens nothing. Absent on real shots.
	Placeholder bool `json:"placeholder,omitempty"`
}

// FoundShot is a part of an answer of the API.
type FoundShot struct {
	// 26 characters.
	ID string `json:"id"`
	// How close the shot is, higher is closer. Compare only within one search.
	Score float64 `json:"score"`
	// Second of the film (of the episode, in a series).
	Time float64 `json:"time"`
	// HH:MM:SS.
	Timecode string   `json:"timecode"`
	Episode  *Episode `json:"episode"`
	Width    int      `json:"width"`
	// Without letterbox bars.
	Height int     `json:"height"`
	Aspect float64 `json:"aspect"`
	// One of: closeup, medium, wide; new values may come.
	Shot string `json:"shot"`
	// One of: low_key, normal, high_key; new values may come.
	Light string `json:"light"`
	// null — not computed yet. One of: red, orange, yellow, green, teal, blue, purple, pink, brown, bw; new values may come.
	Colors []string `json:"colors"`
	// 0–9, where 9 is nine or more.
	Faces int `json:"faces"`
	// Whether the shot has video: a preview and clips.
	HasPreview bool `json:"has_preview"`
	// Shot page on filmstills.io.
	URL string `json:"url"`
	// 480 px WebP. Signed, works for 30 to 31 days in a browser and for at least 24 hours in scripts and on servers: keep the id and ask again, not the link.
	ThumbnailURL string `json:"thumbnail_url"`
	// Silent mp4. Signed like thumbnail_url; null without video.
	PreviewURL *string `json:"preview_url"`
	// Filled only in GET /frames/{id}.
	ShotSeconds *float64 `json:"shot_seconds"`
	// Filled only in GET /frames/{id}.
	ClipSeconds *float64  `json:"clip_seconds"`
	Film        *ShotFilm `json:"film"`
}

// ShotDetails is a part of an answer of the API.
type ShotDetails struct {
	// 26 characters.
	ID string `json:"id"`
	// Second of the film (of the episode, in a series).
	Time float64 `json:"time"`
	// HH:MM:SS.
	Timecode string   `json:"timecode"`
	Episode  *Episode `json:"episode"`
	Width    int      `json:"width"`
	// Without letterbox bars.
	Height int     `json:"height"`
	Aspect float64 `json:"aspect"`
	// One of: closeup, medium, wide; new values may come.
	Shot string `json:"shot"`
	// One of: low_key, normal, high_key; new values may come.
	Light string `json:"light"`
	// null — not computed yet. One of: red, orange, yellow, green, teal, blue, purple, pink, brown, bw; new values may come.
	Colors []string `json:"colors"`
	// 0–9, where 9 is nine or more.
	Faces int `json:"faces"`
	// Whether the shot has video: a preview and clips.
	HasPreview bool `json:"has_preview"`
	// Shot page on filmstills.io.
	URL string `json:"url"`
	// 480 px WebP. Signed, works for 30 to 31 days in a browser and for at least 24 hours in scripts and on servers: keep the id and ask again, not the link.
	ThumbnailURL string `json:"thumbnail_url"`
	// Silent mp4. Signed like thumbnail_url; null without video.
	PreviewURL *string `json:"preview_url"`
	// Filled only in GET /frames/{id}.
	ShotSeconds *float64 `json:"shot_seconds"`
	// Filled only in GET /frames/{id}.
	ClipSeconds *float64             `json:"clip_seconds"`
	Film        *ShotFilm            `json:"film"`
	Neighbors   ShotDetailsNeighbors `json:"neighbors"`
	// Only with faces=1 or names=1; null — faces of this shot are not counted yet.
	People     []Face `json:"people,omitempty"`
	PeopleNote string `json:"people_note,omitempty"`
}

// ShotDetailsNeighbors is a part of an answer of the API.
type ShotDetailsNeighbors struct {
	Prev *string `json:"prev"`
	Next *string `json:"next"`
}

// Face is a part of an answer of the API.
type Face struct {
	Face  string  `json:"face"`
	Box   FaceBox `json:"box"`
	Named bool    `json:"named"`
	// Only with names=1.
	Person    map[string]any `json:"person,omitempty"`
	Character *string        `json:"character,omitempty"`
}

// FaceBox is a part of an answer of the API.
type FaceBox struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// SearchResults is a part of an answer of the API.
type SearchResults struct {
	Data []FoundShot `json:"data"`
	// Send it as cursor for the next page; null — no more.
	NextCursor *string            `json:"next_cursor"`
	Query      SearchResultsQuery `json:"query"`
	// Only with actor: who was found.
	Actor *SearchResultsActor `json:"actor,omitempty"`
	// Only with actor: why some shots, or all, are missing.
	ActorNote string `json:"actor_note,omitempty"`
}

// SearchResultsQuery is a part of an answer of the API.
type SearchResultsQuery struct {
	Text string  `json:"text"`
	Lang *string `json:"lang"`
}

// Only with actor: who was found.
type SearchResultsActor struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
	URL  string `json:"url"`
}

// ImageSearchResults is a part of an answer of the API.
type ImageSearchResults struct {
	Data []FoundShot `json:"data"`
	// Only when the image is a link to a filmstills.io shot: its id.
	SimilarTo string `json:"similar_to,omitempty"`
}

// SimilarShots is a part of an answer of the API.
type SimilarShots struct {
	Data []FoundShot `json:"data"`
}

// Line is a part of an answer of the API.
type Line struct {
	Text     string    `json:"text"`
	Time     float64   `json:"time"`
	End      *float64  `json:"end"`
	Timecode string    `json:"timecode"`
	Episode  *Episode  `json:"episode"`
	Film     *ShotFilm `json:"film"`
	Frame    Shot      `json:"frame"`
}

// Lines is a part of an answer of the API.
type Lines struct {
	Data []Line `json:"data"`
	// Send it as cursor for the next page; null — no more.
	NextCursor *string `json:"next_cursor"`
}

// ImageLink is a part of an answer of the API.
type ImageLink struct {
	ID     string `json:"id"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	// One of: webp; new values may come.
	Format string `json:"format"`
	URL    string `json:"url"`
	// null for 480 px: that link works like thumbnail_url.
	ExpiresAt *string `json:"expires_at"`
}

// Clip is a part of an answer of the API.
type Clip struct {
	ID      string `json:"id"`
	FrameID string `json:"frame_id"`
	// One of: mp4, gif, webm; new values may come.
	Format string `json:"format"`
	// One of: queued, running, done, failed; new values may come.
	Status   string   `json:"status"`
	Start    *float64 `json:"start"`
	End      *float64 `json:"end"`
	Duration *float64 `json:"duration"`
	// null — not known until the clip is cut.
	HasAudio *bool `json:"has_audio"`
	// Bytes.
	Size *int `json:"size"`
	// Download link, only when status is done.
	URL       *string `json:"url"`
	ExpiresAt *string `json:"expires_at"`
	// What happened, in words, when status is failed.
	Error *string `json:"error"`
}

// ClipAnswer is a part of an answer of the API.
type ClipAnswer struct {
	Clip Clip `json:"clip"`
}

// CatalogFilm is a part of an answer of the API.
type CatalogFilm struct {
	ID string `json:"id"`
	// Use it in /films/{slug} and in the film filter. Can change when a title is corrected; the old slug keeps working.
	Slug string `json:"slug"`
	// English title.
	Title            *string  `json:"title"`
	OriginalTitle    *string  `json:"original_title"`
	Year             *int     `json:"year"`
	Directors        []string `json:"directors"`
	Cinematographers []string `json:"cinematographers"`
	// Film page on filmstills.io.
	URL string `json:"url"`
	// Not the same words as the kind filter: animation finds cartoon and cartoon_series, series finds series and cartoon_series. One of: film, cartoon, series, cartoon_series; new values may come.
	Kind string `json:"kind"`
	// Number of best shots, as in GET /films/{slug}/frames.
	Frames *int `json:"frames"`
}

// Films is a part of an answer of the API.
type Films struct {
	Data []CatalogFilm `json:"data"`
	// Send it as cursor for the next page; null — no more.
	NextCursor *string `json:"next_cursor"`
	Total      *int    `json:"total"`
}

// Film is a part of an answer of the API.
type Film struct {
	ID string `json:"id"`
	// Use it in /films/{slug} and in the film filter. Can change when a title is corrected; the old slug keeps working.
	Slug string `json:"slug"`
	// English title.
	Title            *string  `json:"title"`
	OriginalTitle    *string  `json:"original_title"`
	Year             *int     `json:"year"`
	Directors        []string `json:"directors"`
	Cinematographers []string `json:"cinematographers"`
	// Film page on filmstills.io.
	URL string `json:"url"`
	// Not the same words as the kind filter: animation finds cartoon and cartoon_series, series finds series and cartoon_series. One of: film, cartoon, series, cartoon_series; new values may come.
	Kind string `json:"kind"`
	// Number of best shots, as in GET /films/{slug}/frames.
	Frames    *int      `json:"frames"`
	Countries []string  `json:"countries"`
	ImdbID    *string   `json:"imdb_id"`
	Stats     FilmStats `json:"stats"`
	Palette   []string  `json:"palette"`
	PosterURL *string   `json:"poster_url"`
}

// FilmStats is a part of an answer of the API.
type FilmStats struct {
	Frames *int `json:"frames"`
	// Seconds.
	Duration *float64 `json:"duration"`
	// Seconds.
	AverageShotLength *float64 `json:"average_shot_length"`
	Aspect            *float64 `json:"aspect"`
	// 0–1.
	CloseupShare *float64 `json:"closeup_share"`
	// 0–1.
	LowKeyShare *float64 `json:"low_key_share"`
}

// FilmShots is a part of an answer of the API.
type FilmShots struct {
	Film FilmOfShots `json:"film"`
	Data []Shot      `json:"data"`
	// Send it as cursor for the next page; null — no more.
	NextCursor *string `json:"next_cursor"`
	// Only with actor: who was found.
	Actor *FilmShotsActor `json:"actor,omitempty"`
	// Only with actor: why some shots, or all, are missing.
	ActorNote string `json:"actor_note,omitempty"`
	// Only with actor: how many shots in all.
	Total *int `json:"total,omitempty"`
}

// Only with actor: who was found.
type FilmShotsActor struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
	URL  string `json:"url"`
}

// FilmOfShots is a part of an answer of the API.
type FilmOfShots struct {
	ID string `json:"id"`
	// Use it in /films/{slug} and in the film filter. Can change when a title is corrected; the old slug keeps working.
	Slug string `json:"slug"`
	// English title.
	Title            *string  `json:"title"`
	OriginalTitle    *string  `json:"original_title"`
	Year             *int     `json:"year"`
	Directors        []string `json:"directors"`
	Cinematographers []string `json:"cinematographers"`
	// Film page on filmstills.io.
	URL string `json:"url"`
	// Not the same words as the kind filter: animation finds cartoon and cartoon_series, series finds series and cartoon_series. One of: film, cartoon, series, cartoon_series; new values may come.
	Kind string `json:"kind,omitempty"`
	// Number of best shots, as in GET /films/{slug}/frames.
	Frames *int `json:"frames,omitempty"`
}

// SavedShot is a part of an answer of the API.
type SavedShot struct {
	ID      string  `json:"id"`
	SavedAt *string `json:"saved_at"`
	// Only in GET /saved?folder=….
	AddedToFolderAt string `json:"added_to_folder_at,omitempty"`
	// true — taken off the site, no links.
	Removed      bool              `json:"removed"`
	Time         float64           `json:"time"`
	Timecode     string            `json:"timecode"`
	Width        int               `json:"width"`
	Height       int               `json:"height"`
	Aspect       float64           `json:"aspect"`
	Shot         *string           `json:"shot"`
	HasPreview   bool              `json:"has_preview"`
	URL          *string           `json:"url"`
	ThumbnailURL *string           `json:"thumbnail_url"`
	PreviewURL   *string           `json:"preview_url"`
	Film         SavedShotFilm     `json:"film"`
	Folders      []SavedShotFolder `json:"folders"`
}

// SavedShotFilm is a part of an answer of the API.
type SavedShotFilm struct {
	ID    *string `json:"id"`
	Slug  *string `json:"slug"`
	Title *string `json:"title"`
	URL   *string `json:"url"`
}

// SavedShotFolder is a part of an answer of the API.
type SavedShotFolder struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// SavedShots is a part of an answer of the API.
type SavedShots struct {
	Data []SavedShot `json:"data"`
	// Send it as cursor for the next page; null — no more.
	NextCursor *string `json:"next_cursor"`
	Total      int     `json:"total"`
	// Only with folder: the folder itself.
	Folder *Folder `json:"folder,omitempty"`
}

// RemovedShot is a part of an answer of the API.
type RemovedShot struct {
	ID    string `json:"id"`
	Saved bool   `json:"saved"`
}

// Folder is a part of an answer of the API.
type Folder struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Count       int     `json:"count"`
	URL         string  `json:"url"`
	CreatedAt   *string `json:"created_at"`
	LastAddedAt *string `json:"last_added_at"`
}

// Folders is a part of an answer of the API.
type Folders struct {
	Data []Folder `json:"data"`
}

// DeletedFolder is a part of an answer of the API.
type DeletedFolder struct {
	ID      int  `json:"id"`
	Deleted bool `json:"deleted"`
}
