// Package filmstills is the official Go client of the filmstills API: search reference shots from real films by
// description, by image or by a line of dialogue, and get stills and short clips.
//
//	client, err := filmstills.New() // reads FILMSTILLS_API_KEY
//	results, err := client.Search(ctx, "neon rain at night", &filmstills.SearchOptions{Shot: "wide", Limit: 10})
//
// Answers are structs with the fields of the API reference, https://filmstills.io/docs/api.
package filmstills

//go:generate go run ./internal/gen/generate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the address of the API.
const DefaultBaseURL = "https://filmstills.io/api/v1"

const userAgent = "filmstills-go/" + Version

// Worth another try: the request was refused before any work was done.
var retryCodes = map[string]bool{"rate_limited": true, "too_many_at_once": true, "busy": true}

// Client calls the filmstills API. It is safe for use by several goroutines at once.
type Client struct {
	apiKey       string
	baseURL      string
	userAgent    string
	timeout      time.Duration
	maxRetries   int
	maxRetryWait time.Duration
	http         *http.Client
	sleep        func(context.Context, time.Duration) error
}

// Option changes a setting of New.
type Option func(*Client) error

// WithAPIKey sets the key. Without it the key is read from the FILMSTILLS_API_KEY environment variable.
func WithAPIKey(key string) Option {
	return func(c *Client) error { c.apiKey = key; return nil }
}

// WithBaseURL sets another address of the API, such as a test server.
func WithBaseURL(base string) Option {
	return func(c *Client) error { c.baseURL = strings.TrimRight(base, "/"); return nil }
}

// WithHTTPClient sets the http.Client for requests, for proxies and tests.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) error {
		if client == nil {
			return errors.New("filmstills: WithHTTPClient(nil)")
		}
		c.http = client
		return nil
	}
}

// WithTimeout sets how long to wait for one answer. Default 30 seconds.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Client) error { c.timeout = timeout; return nil }
}

// WithMaxRetries sets how many times to repeat a request when the API is busy or the connection breaks. Default 2;
// 0 turns repeats off.
func WithMaxRetries(retries int) Option {
	return func(c *Client) error { c.maxRetries = retries; return nil }
}

// WithMaxRetryWait sets the longest wait before a repeat; when the API asks for more, the error is returned.
// Default 60 seconds.
func WithMaxRetryWait(wait time.Duration) Option {
	return func(c *Client) error { c.maxRetryWait = wait; return nil }
}

// WithUserAgent lets a package built on this client name itself, such as "my-package/1.0": it goes before the name
// of the client in the User-Agent header.
func WithUserAgent(product string) Option {
	return func(c *Client) error {
		product = strings.TrimSpace(product)
		if !printable(product) {
			return errors.New("filmstills: the user agent must be plain ASCII text in one line, such as my-package/1.0")
		}
		if product != "" {
			c.userAgent = product + " " + userAgent
		}
		return nil
	}
}

func printable(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] < 0x20 || text[i] > 0x7e {
			return false
		}
	}
	return true
}

// New makes a client. The key comes from WithAPIKey or the FILMSTILLS_API_KEY environment variable.
func New(options ...Option) (*Client, error) {
	c := &Client{
		baseURL:      DefaultBaseURL,
		userAgent:    userAgent,
		timeout:      30 * time.Second,
		maxRetries:   2,
		maxRetryWait: 60 * time.Second,
		http:         http.DefaultClient,
		sleep:        sleep,
	}
	for _, option := range options {
		if err := option(c); err != nil {
			return nil, err
		}
	}
	if c.apiKey == "" {
		c.apiKey = os.Getenv("FILMSTILLS_API_KEY")
	}
	// The key never goes into an error text: it could get into logs.
	c.apiKey = strings.TrimSpace(c.apiKey)
	if c.apiKey == "" {
		return nil, errors.New("filmstills: no API key: pass WithAPIKey or set FILMSTILLS_API_KEY. " +
			"Get a key at https://filmstills.io/account/api")
	}
	if !printable(c.apiKey) {
		return nil, errors.New("filmstills: the API key has characters that no key has, such as a line break " +
			"inside it or a letter that is not Latin. Check WithAPIKey or FILMSTILLS_API_KEY")
	}
	return c, nil
}

// Search

// Search finds shots by a description in English of what one frame shows: people, objects, place, light, framing.
func (c *Client) Search(ctx context.Context, q string, options *SearchOptions) (*SearchResults, error) {
	var answer SearchResults
	return &answer, c.call(ctx, http.MethodGet, "/search", request{query: withQ(q, options.pairs())}, &answer)
}

// ImageQuery is the image of SearchByImage: either a file in Image (JPEG, PNG or WebP, up to 5 MB) or a public link
// in URL.
type ImageQuery struct {
	Image []byte
	URL   string
	ImageSearchOptions
}

// SearchByImage finds shots that look like an image.
func (c *Client) SearchByImage(ctx context.Context, query ImageQuery) (*ImageSearchResults, error) {
	if (query.Image == nil) == (query.URL == "") {
		return nil, errors.New("filmstills: pass either Image or URL")
	}
	pairs := query.ImageSearchOptions.pairs()
	var r request
	if query.Image == nil {
		body := map[string]string{"url": query.URL}
		for _, p := range pairs {
			body[p.name] = p.value
		}
		r.json = body
	} else {
		var form bytes.Buffer
		writer := multipart.NewWriter(&form)
		for _, p := range pairs {
			_ = writer.WriteField(p.name, p.value)
		}
		header := textproto.MIMEHeader{}
		header.Set("Content-Disposition", `form-data; name="image"; filename="image"`)
		header.Set("Content-Type", http.DetectContentType(query.Image))
		part, _ := writer.CreatePart(header)
		_, _ = part.Write(query.Image)
		_ = writer.Close()
		r.form, r.formType = form.Bytes(), writer.FormDataContentType()
	}
	var answer ImageSearchResults
	return &answer, c.call(ctx, http.MethodPost, "/search/image", r, &answer)
}

// Lines finds where a line of dialogue is spoken, in English, and the shot on screen. With no clean shot at that
// line, its frame has Placeholder set, and the id of that frame opens nothing.
func (c *Client) Lines(ctx context.Context, q string, options *LinesOptions) (*Lines, error) {
	var answer Lines
	return &answer, c.call(ctx, http.MethodGet, "/lines", request{query: withQ(q, options.pairs())}, &answer)
}

// Similar finds shots that look like this one, from any film.
func (c *Client) Similar(ctx context.Context, frameID string, options *SimilarOptions) (*SimilarShots, error) {
	path, err := pathOf("frames", frameID, "similar")
	if err != nil {
		return nil, err
	}
	var answer SimilarShots
	return &answer, c.call(ctx, http.MethodGet, path, request{query: options.pairs()}, &answer)
}

// Shots and clips

// Frame gives one shot with its film and its neighbours. Lists already carry each shot: do not fetch them one by one.
// With FrameOptions it also gives People: where each face is, and with Names the actor and the character. Names have
// a daily limit, and PeopleNote says when it is used up.
func (c *Client) Frame(ctx context.Context, frameID string, options ...*FrameOptions) (*ShotDetails, error) {
	path, err := pathOf("frames", frameID)
	if err != nil {
		return nil, err
	}
	var query []pair
	for _, o := range options {
		query = append(query, o.pairs()...)
	}
	var answer ShotDetails
	return &answer, c.call(ctx, http.MethodGet, path, request{query: query}, &answer)
}

// Image gives a link to the image: 480, 960, 1280 or 1920 px wide; 0 means the default, 960. Above 480 px it counts
// as a download.
func (c *Client) Image(ctx context.Context, frameID string, width int) (*ImageLink, error) {
	path, err := pathOf("frames", frameID, "image")
	if err != nil {
		return nil, err
	}
	var query []pair
	if width != 0 {
		query = []pair{{"w", strconv.Itoa(width)}}
	}
	var answer ImageLink
	return &answer, c.call(ctx, http.MethodGet, path, request{query: query}, &answer)
}

// OrderClip orders a clip of the shot; for a line of dialogue pass its Time and End. It may not be ready yet: see
// WaitForClip.
func (c *Client) OrderClip(ctx context.Context, frameID string, options *ClipOptions) (*Clip, error) {
	path, err := pathOf("frames", frameID, "clips")
	if err != nil {
		return nil, err
	}
	if options == nil {
		options = &ClipOptions{}
	}
	var answer ClipAnswer
	if err := c.call(ctx, http.MethodPost, path, request{json: options}, &answer); err != nil {
		return nil, err
	}
	return &answer.Clip, nil
}

// Clip gives the state of an ordered clip. Asking about a clip that is not ready is free.
func (c *Client) Clip(ctx context.Context, clipID string) (*Clip, error) {
	path, err := pathOf("clips", clipID)
	if err != nil {
		return nil, err
	}
	var answer ClipAnswer
	if err := c.call(ctx, http.MethodGet, path, request{}, &answer); err != nil {
		return nil, err
	}
	return &answer.Clip, nil
}

// WaitOptions shape WaitForClip.
type WaitOptions struct {
	// Timeout is how long to wait in all. Default 2 minutes.
	Timeout time.Duration
	// Interval is the pause between questions. Default 2 seconds.
	Interval time.Duration
}

// WaitForClip waits until the clip is ready and returns it with its URL. It returns a *ClipError when the clip
// failed or was not ready in time.
func (c *Client) WaitForClip(ctx context.Context, clipID string, options *WaitOptions) (*Clip, error) {
	timeout, interval := 2*time.Minute, 2*time.Second
	if options != nil && options.Timeout > 0 {
		timeout = options.Timeout
	}
	if options != nil && options.Interval > 0 {
		interval = options.Interval
	}
	waited := time.Duration(0)
	for {
		clip, err := c.Clip(ctx, clipID)
		if err != nil {
			return nil, err
		}
		switch clip.Status {
		case "done":
			return clip, nil
		case "failed":
			message := "The clip could not be made."
			if clip.Error != nil {
				message = *clip.Error
			}
			return nil, &ClipError{Message: message}
		}
		if waited+interval > timeout {
			return nil, &ClipError{Message: fmt.Sprintf("Clip %s is not ready after %s; ask again later with Clip.", clipID, timeout)}
		}
		if err := c.sleep(ctx, interval); err != nil {
			return nil, err
		}
		waited += interval
	}
}

// Download gets the file behind a link from Image, 960 px or wider, or from a clip. The API key is not sent.
// Thumbnails and previews are for showing to people: the site may refuse them to programs.
func (c *Client) Download(ctx context.Context, link string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	response, err := c.http.Do(req)
	if err != nil {
		return nil, &ConnectionError{Err: err}
	}
	defer response.Body.Close()
	file, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, &ConnectionError{Err: err}
	}
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return nil, errorFrom(response.StatusCode, nil, nil)
	}
	return file, nil
}

// Films

// Films gives the catalog.
func (c *Client) Films(ctx context.Context, options *FilmsOptions) (*Films, error) {
	var answer Films
	return &answer, c.call(ctx, http.MethodGet, "/films", request{query: options.pairs()}, &answer)
}

// Film gives a film and its numbers: shot length, aspect ratio, palette and more.
func (c *Client) Film(ctx context.Context, slug string) (*Film, error) {
	path, err := pathOf("films", slug)
	if err != nil {
		return nil, err
	}
	var answer Film
	return &answer, c.call(ctx, http.MethodGet, path, request{}, &answer)
}

// FilmFrames gives the best shots of a film; with Actor, all shots of this actor in it.
func (c *Client) FilmFrames(ctx context.Context, slug string, options *FilmFramesOptions) (*FilmShots, error) {
	path, err := pathOf("films", slug, "frames")
	if err != nil {
		return nil, err
	}
	var answer FilmShots
	return &answer, c.call(ctx, http.MethodGet, path, request{query: options.pairs()}, &answer)
}

// Saved shots and folders

// Saved gives your saved shots, newest first; with Folder, only the shots of that folder.
func (c *Client) Saved(ctx context.Context, options *SavedOptions) (*SavedShots, error) {
	var answer SavedShots
	return &answer, c.call(ctx, http.MethodGet, "/saved", request{query: options.pairs()}, &answer)
}

// Save saves a shot. With folders, even an empty list, it puts the shot in exactly these folders; with nil its
// folders stay as they are.
func (c *Client) Save(ctx context.Context, frameID string, folders []int) (*SavedShot, error) {
	path, err := pathOf("saved", frameID)
	if err != nil {
		return nil, err
	}
	body := map[string]any{}
	if folders != nil {
		body["folders"] = folders
	}
	var answer SavedShot
	return &answer, c.call(ctx, http.MethodPut, path, request{json: body}, &answer)
}

// Unsave takes a shot out of your saved shots and every folder.
func (c *Client) Unsave(ctx context.Context, frameID string) (*RemovedShot, error) {
	path, err := pathOf("saved", frameID)
	if err != nil {
		return nil, err
	}
	var answer RemovedShot
	return &answer, c.call(ctx, http.MethodDelete, path, request{}, &answer)
}

// Folders gives your folders.
func (c *Client) Folders(ctx context.Context) ([]Folder, error) {
	var answer Folders
	if err := c.call(ctx, http.MethodGet, "/folders", request{}, &answer); err != nil {
		return nil, err
	}
	return answer.Data, nil
}

// CreateFolder creates a folder, or returns the one you already have with this name.
func (c *Client) CreateFolder(ctx context.Context, name string) (*Folder, error) {
	var answer Folder
	return &answer, c.call(ctx, http.MethodPost, "/folders", request{json: map[string]string{"name": name}}, &answer)
}

// RenameFolder renames a folder.
func (c *Client) RenameFolder(ctx context.Context, folderID int, name string) (*Folder, error) {
	var answer Folder
	return &answer, c.call(ctx, http.MethodPatch, "/folders/"+strconv.Itoa(folderID), request{json: map[string]string{"name": name}}, &answer)
}

// DeleteFolder deletes a folder; its shots stay saved.
func (c *Client) DeleteFolder(ctx context.Context, folderID int) (*DeletedFolder, error) {
	var answer DeletedFolder
	return &answer, c.call(ctx, http.MethodDelete, "/folders/"+strconv.Itoa(folderID), request{}, &answer)
}

// AddToFolder adds a shot to a folder, saving it if needed.
func (c *Client) AddToFolder(ctx context.Context, folderID int, frameID string) (*SavedShot, error) {
	path, err := pathOf("folders", strconv.Itoa(folderID), "frames", frameID)
	if err != nil {
		return nil, err
	}
	var answer SavedShot
	return &answer, c.call(ctx, http.MethodPut, path, request{}, &answer)
}

// RemoveFromFolder takes a shot out of a folder; it stays saved.
func (c *Client) RemoveFromFolder(ctx context.Context, folderID int, frameID string) (*SavedShot, error) {
	path, err := pathOf("folders", strconv.Itoa(folderID), "frames", frameID)
	if err != nil {
		return nil, err
	}
	var answer SavedShot
	return &answer, c.call(ctx, http.MethodDelete, path, request{}, &answer)
}

// Requests

type pair struct{ name, value string }

type request struct {
	query    []pair
	json     any
	form     []byte
	formType string
}

func withQ(q string, options []pair) []pair {
	return append([]pair{{"q", q}}, options...)
}

// pathOf joins the parts of a path. An id never reaches another endpoint: "", "." and ".." are refused and "/" is
// escaped.
func pathOf(parts ...string) (string, error) {
	var path strings.Builder
	for _, part := range parts {
		if strings.Trim(part, ".") == "" {
			return "", fmt.Errorf("filmstills: not a valid id: %q", part)
		}
		path.WriteString("/" + url.PathEscape(part))
	}
	return path.String(), nil
}

func (c *Client) call(ctx context.Context, method, path string, r request, answer any) error {
	target, err := url.Parse(c.baseURL + path)
	if err != nil {
		return err
	}
	if len(r.query) > 0 {
		values := url.Values{}
		for _, p := range r.query {
			values.Set(p.name, p.value)
		}
		target.RawQuery = values.Encode()
	}
	var body []byte
	contentType := ""
	switch {
	case r.form != nil:
		body, contentType = r.form, r.formType
	case r.json != nil:
		if body, err = json.Marshal(r.json); err != nil {
			return err
		}
		contentType = "application/json"
	}

	for attempt := 0; ; attempt++ {
		status, text, retryAfter, err := c.send(ctx, method, target.String(), body, contentType)
		var failure error
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			failure = &ConnectionError{Err: err}
		} else if status >= 200 && status <= 299 && json.Valid(text) {
			return json.Unmarshal(text, answer)
		} else {
			failure = errorFrom(status, text, retryAfter)
		}
		if attempt >= c.maxRetries {
			return failure
		}
		delay, again := c.retryDelay(failure, method, attempt)
		if !again {
			return failure
		}
		if err := c.sleep(ctx, delay); err != nil {
			return err
		}
	}
}

func (c *Client) send(ctx context.Context, method, target string, body []byte, contentType string) (int, []byte, *float64, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("User-Agent", c.userAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	response, err := c.http.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer response.Body.Close()
	text, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, nil, nil, err
	}
	var retryAfter *float64
	if seconds, err := strconv.ParseFloat(strings.TrimSpace(response.Header.Get("Retry-After")), 64); err == nil && seconds >= 0 {
		retryAfter = &seconds
	}
	return response.StatusCode, text, retryAfter, nil
}

// retryDelay says how long to wait before another try, and whether there should be one.
func (c *Client) retryDelay(failure error, method string, attempt int) (time.Duration, bool) {
	safe := method != http.MethodPost // a POST may have worked before the connection broke
	var refusal *APIError
	if errors.As(failure, &refusal) {
		again := retryCodes[refusal.Code] || (safe && (refusal.Status == 502 || refusal.Status == 503 || refusal.Status == 504))
		if !again {
			return 0, false
		}
		if refusal.HasRetryAfter {
			return refusal.RetryAfter, refusal.RetryAfter <= c.maxRetryWait
		}
	} else if !safe {
		return 0, false
	}
	delay := time.Duration(float64(500*time.Millisecond) * float64(int(1)<<attempt) * (1 + rand.Float64()/4))
	if delay > c.maxRetryWait {
		delay = c.maxRetryWait
	}
	return delay, true
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
