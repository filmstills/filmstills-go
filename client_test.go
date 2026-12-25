package filmstills

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/filmstills/filmstills-go/internal/gen"
)

const shotID = "1RNJ47E65GH2BH8VGS9ZM5H3BV"

type answer struct {
	status  int
	body    string
	headers map[string]string
	broken  bool // the connection breaks
}

type seen struct {
	method, path, rawPath string
	query                 map[string][]string
	header                http.Header
	body                  []byte
}

// fake plays the API: gives the prepared answers in turn (the last one again and again) and keeps the requests.
type fake struct {
	t        *testing.T
	mu       sync.Mutex
	answers  []answer
	requests []seen
	slept    []time.Duration
	client   *Client
	server   *httptest.Server
}

func newFake(t *testing.T, answers ...answer) *fake {
	t.Helper()
	if len(answers) == 0 {
		answers = []answer{{body: `{"data": [], "clip": {}}`}}
	}
	f := &fake{t: t, answers: answers}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)
	client, err := New(WithAPIKey("fs_test"), WithBaseURL(f.server.URL+"/api/v1"))
	if err != nil {
		t.Fatal(err)
	}
	client.sleep = func(_ context.Context, d time.Duration) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.slept = append(f.slept, d)
		return nil
	}
	f.client = client
	return f
}

func (f *fake) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.requests = append(f.requests, seen{r.Method, r.URL.Path, r.URL.RawPath, r.URL.Query(), r.Header.Clone(), body})
	a := f.answers[0]
	if len(f.answers) > 1 {
		f.answers = f.answers[1:]
	}
	f.mu.Unlock()
	if a.broken {
		hijacker := w.(http.Hijacker)
		conn, _, _ := hijacker.Hijack()
		conn.Close()
		return
	}
	for name, value := range a.headers {
		w.Header().Set(name, value)
	}
	if a.status == 0 {
		a.status = 200
	}
	w.WriteHeader(a.status)
	_, _ = io.WriteString(w, a.body)
}

// got gives the requests so far.
func (f *fake) got() []seen {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]seen(nil), f.requests...)
}

func refusal(status int, code string, retryAfter string) answer {
	a := answer{status: status, body: `{"error": {"code": "` + code + `", "message": "Sorry.", "details": {"resets_at": "2026-12-21T00:00:00Z"}}}`}
	if retryAfter != "" {
		a.headers = map[string]string{"Retry-After": retryAfter}
	}
	return a
}

func float(v float64) *float64 { return &v }

var filters = SearchOptions{
	Shot: "wide", Light: "low_key", Color: []string{"teal", "orange"}, Faces: "1", Aspect: "2.39",
	Kind: "film", Decade: "1980", Film: "alien-1979", Limit: 5,
}

// operationId -> a call with every option there is.
var calls = map[string]func(context.Context, *Client) error{
	"search": func(ctx context.Context, c *Client) error {
		options := filters
		options.Actor = "sigourney-weaver"
		options.Cursor = "c"
		_, err := c.Search(ctx, "neon rain", &options)
		return err
	},
	"searchByImage": func(ctx context.Context, c *Client) error {
		f := filters
		_, err := c.SearchByImage(ctx, ImageQuery{URL: "https://example.com/a.jpg", ImageSearchOptions: ImageSearchOptions{
			Shot: f.Shot, Light: f.Light, Color: f.Color, Faces: f.Faces, Aspect: f.Aspect, Kind: f.Kind, Decade: f.Decade, Film: f.Film, Limit: f.Limit,
		}})
		return err
	},
	"lines": func(ctx context.Context, c *Client) error {
		_, err := c.Lines(ctx, "you are special", &LinesOptions{Film: "alien-1979", Limit: 5, Cursor: "c"})
		return err
	},
	"similar": func(ctx context.Context, c *Client) error {
		f := filters
		_, err := c.Similar(ctx, shotID, &SimilarOptions{
			Shot: f.Shot, Light: f.Light, Color: f.Color, Faces: f.Faces, Aspect: f.Aspect, Kind: f.Kind, Decade: f.Decade, Film: f.Film, Limit: f.Limit,
		})
		return err
	},
	"frame": func(ctx context.Context, c *Client) error {
		_, err := c.Frame(ctx, shotID, &FrameOptions{Faces: true, Names: true})
		return err
	},
	"image": func(ctx context.Context, c *Client) error { _, err := c.Image(ctx, shotID, 1280); return err },
	"orderClip": func(ctx context.Context, c *Client) error {
		_, err := c.OrderClip(ctx, shotID, &ClipOptions{Format: "gif", Time: float(1.5), End: float(3)})
		return err
	},
	"clip": func(ctx context.Context, c *Client) error { _, err := c.Clip(ctx, "clp_1"); return err },
	"films": func(ctx context.Context, c *Client) error {
		_, err := c.Films(ctx, &FilmsOptions{Letter: "#", Decade: 1980, Kind: "film", Sort: "year", Limit: 5, Cursor: "c"})
		return err
	},
	"film": func(ctx context.Context, c *Client) error { _, err := c.Film(ctx, "alien-1979"); return err },
	"filmFrames": func(ctx context.Context, c *Client) error {
		_, err := c.FilmFrames(ctx, "alien-1979", &FilmFramesOptions{Actor: "sigourney-weaver", Limit: 5, Cursor: "c"})
		return err
	},
	"saved": func(ctx context.Context, c *Client) error {
		_, err := c.Saved(ctx, &SavedOptions{Folder: 12, Limit: 5, Cursor: "c"})
		return err
	},
	"save":             func(ctx context.Context, c *Client) error { _, err := c.Save(ctx, shotID, []int{12}); return err },
	"unsave":           func(ctx context.Context, c *Client) error { _, err := c.Unsave(ctx, shotID); return err },
	"folders":          func(ctx context.Context, c *Client) error { _, err := c.Folders(ctx); return err },
	"createFolder":     func(ctx context.Context, c *Client) error { _, err := c.CreateFolder(ctx, "Neon"); return err },
	"renameFolder":     func(ctx context.Context, c *Client) error { _, err := c.RenameFolder(ctx, 12, "Neon"); return err },
	"deleteFolder":     func(ctx context.Context, c *Client) error { _, err := c.DeleteFolder(ctx, 12); return err },
	"addToFolder":      func(ctx context.Context, c *Client) error { _, err := c.AddToFolder(ctx, 12, shotID); return err },
	"removeFromFolder": func(ctx context.Context, c *Client) error { _, err := c.RemoveFromFolder(ctx, 12, shotID); return err },
}

type operation struct {
	method, path string
	query        []string
	body         []string
}

func operations(t *testing.T) map[string]operation {
	t.Helper()
	data, err := os.ReadFile("openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]struct {
			OperationID string `json:"operationId"`
			Parameters  []struct {
				Name string `json:"name"`
				In   string `json:"in"`
			} `json:"parameters"`
			RequestBody struct {
				Content map[string]struct {
					Schema struct {
						Properties map[string]any `json:"properties"`
					} `json:"schema"`
				} `json:"content"`
			} `json:"requestBody"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	result := map[string]operation{}
	for path, methods := range spec.Paths {
		for method, o := range methods {
			op := operation{method: strings.ToUpper(method), path: path, query: []string{}, body: []string{}}
			for _, p := range o.Parameters {
				if p.In == "query" {
					op.query = append(op.query, p.Name)
				}
			}
			for name := range o.RequestBody.Content["application/json"].Schema.Properties {
				op.body = append(op.body, name)
			}
			sort.Strings(op.query)
			sort.Strings(op.body)
			result[o.OperationID] = op
		}
	}
	return result
}

func keys[V any](m map[string]V) []string {
	list := []string{}
	for key := range m {
		list = append(list, key)
	}
	sort.Strings(list)
	return list
}

func TestEveryOperationHasAMethod(t *testing.T) {
	if got, want := keys(calls), keys(operations(t)); !reflect.DeepEqual(got, want) {
		t.Fatalf("methods %v, operations of the API %v", got, want)
	}
}

func TestMethodsMatchTheAPIDescription(t *testing.T) {
	for id, op := range operations(t) {
		t.Run(id, func(t *testing.T) {
			call, ok := calls[id]
			if !ok {
				t.Skip("no method")
			}
			f := newFake(t)
			if err := call(context.Background(), f.client); err != nil {
				t.Fatal(err)
			}
			r := f.got()[0]
			if r.method != op.method {
				t.Errorf("method %s, want %s", r.method, op.method)
			}
			parts := strings.Split(op.path, "/")
			for i, part := range parts {
				if strings.HasPrefix(part, "{") {
					parts[i] = "[^/]+"
				} else {
					parts[i] = regexp.QuoteMeta(part)
				}
			}
			if !regexp.MustCompile("^/api/v1" + strings.Join(parts, "/") + "$").MatchString(r.path) {
				t.Errorf("path %s, want %s", r.path, op.path)
			}
			if got := r.header.Get("Authorization"); got != "Bearer fs_test" {
				t.Errorf("Authorization %q", got)
			}
			if got := r.header.Get("User-Agent"); got != "filmstills-go/"+Version {
				t.Errorf("User-Agent %q", got)
			}
			// Every parameter the API has is sent, and nothing else: a new one in openapi.json fails here.
			if got := keys(r.query); !reflect.DeepEqual(got, op.query) {
				t.Errorf("query %v, want %v", got, op.query)
			}
			sent := map[string]any{}
			if len(r.body) > 0 {
				if err := json.Unmarshal(r.body, &sent); err != nil {
					t.Fatal(err)
				}
			}
			if got := keys(sent); !reflect.DeepEqual(got, op.body) {
				t.Errorf("body %v, want %v", got, op.body)
			}
		})
	}
}

func TestTypesAreUpToDate(t *testing.T) {
	spec, err := os.ReadFile("openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	want, err := gen.Generate(spec)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile("types.go")
	if !bytes.Equal(got, want) {
		t.Fatal("types.go is out of date: run go generate")
	}
}

func TestTheVersionIsInTheChangelog(t *testing.T) {
	changelog, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(changelog), "\n## "+Version+"\n") {
		t.Fatalf("CHANGELOG.md has no section for %s", Version)
	}
}

func TestTwoColorsGoAsOneValue(t *testing.T) {
	f := newFake(t)
	if _, err := f.client.Search(context.Background(), "neon", &SearchOptions{Color: []string{"teal", "orange"}}); err != nil {
		t.Fatal(err)
	}
	if got := f.got()[0].query["color"]; !reflect.DeepEqual(got, []string{"teal,orange"}) {
		t.Fatalf("color %v", got)
	}
}

func TestZeroOptionsAreNotSent(t *testing.T) {
	f := newFake(t)
	if _, err := f.client.Search(context.Background(), "neon", nil); err != nil {
		t.Fatal(err)
	}
	if got := keys(f.got()[0].query); !reflect.DeepEqual(got, []string{"q"}) {
		t.Fatalf("query %v", got)
	}
	// Zero is a real time.
	if _, err := f.client.OrderClip(context.Background(), shotID, &ClipOptions{Time: float(0), End: float(2.5)}); err != nil {
		t.Fatal(err)
	}
	if got := string(f.got()[1].body); got != `{"time":0,"end":2.5}` {
		t.Fatalf("body %s", got)
	}
}

func TestAnswersAreUnwrapped(t *testing.T) {
	f := newFake(t,
		answer{body: `{"clip": {"id": "clp_1", "status": "queued"}}`},
		answer{body: `{"data": [{"id": 3, "name": "Neon", "count": 0, "url": "u", "created_at": null, "last_added_at": null}]}`},
	)
	clip, err := f.client.OrderClip(context.Background(), shotID, nil)
	if err != nil || clip.ID != "clp_1" || clip.Status != "queued" {
		t.Fatalf("%+v %v", clip, err)
	}
	if string(f.got()[0].body) != "{}" {
		t.Fatalf("body %s", f.got()[0].body)
	}
	folders, err := f.client.Folders(context.Background())
	if err != nil || len(folders) != 1 || folders[0].Name != "Neon" {
		t.Fatalf("%+v %v", folders, err)
	}
}

func TestALineWithoutACleanShot(t *testing.T) {
	f := newFake(t, answer{body: `{"data": [{"text": "Hi.", "time": 12.5, "end": null, "timecode": "00:00:12",
		"episode": null, "film": null, "frame": {"id": "X", "shot": "unknown", "light": "unknown", "placeholder": true}}],
		"next_cursor": null}`})
	lines, err := f.client.Lines(context.Background(), "hi", nil)
	if err != nil {
		t.Fatal(err)
	}
	line := lines.Data[0]
	if !line.Frame.Placeholder || line.Frame.Shot != "unknown" || line.End != nil || lines.NextCursor != nil {
		t.Fatalf("%+v", line)
	}
}

func TestAnImageFileIsUploaded(t *testing.T) {
	f := newFake(t)
	png := []byte("\x89PNG\r\n\x1a\nrest")
	_, err := f.client.SearchByImage(context.Background(), ImageQuery{Image: png, ImageSearchOptions: ImageSearchOptions{Color: []string{"teal", "orange"}, Limit: 20}})
	if err != nil {
		t.Fatal(err)
	}
	r := f.got()[0]
	kind, params, err := mime.ParseMediaType(r.header.Get("Content-Type"))
	if err != nil || kind != "multipart/form-data" {
		t.Fatalf("Content-Type %q", r.header.Get("Content-Type"))
	}
	form, err := multipart.NewReader(bytes.NewReader(r.body), params["boundary"]).ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	if form.Value["color"][0] != "teal,orange" || form.Value["limit"][0] != "20" {
		t.Fatalf("fields %v", form.Value)
	}
	file := form.File["image"][0]
	if file.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("file type %q", file.Header.Get("Content-Type"))
	}
	opened, _ := file.Open()
	sent, _ := io.ReadAll(opened)
	if !bytes.Equal(sent, png) {
		t.Fatal("another file was sent")
	}
	if _, err := f.client.SearchByImage(context.Background(), ImageQuery{}); err == nil {
		t.Fatal("neither image nor url: want an error")
	}
	if _, err := f.client.SearchByImage(context.Background(), ImageQuery{Image: png, URL: "https://example.com/a.jpg"}); err == nil {
		t.Fatal("both image and url: want an error")
	}
}

func TestAnEmptyFolderListIsSentNoListIsNot(t *testing.T) {
	f := newFake(t)
	ctx := context.Background()
	_, _ = f.client.Save(ctx, shotID, []int{})
	_, _ = f.client.Save(ctx, shotID, nil)
	if got := string(f.got()[0].body); got != `{"folders":[]}` {
		t.Fatalf("empty list: %s", got)
	}
	if got := string(f.got()[1].body); got != `{}` {
		t.Fatalf("no list: %s", got)
	}
}

func TestIDsStayInTheirPlace(t *testing.T) {
	f := newFake(t)
	ctx := context.Background()
	if _, err := f.client.Frame(ctx, "a/b?c"); err != nil {
		t.Fatal(err)
	}
	if got := f.got()[0].path; got != "/api/v1/frames/a/b?c" || f.got()[0].rawPath != "/api/v1/frames/a%2Fb%3Fc" {
		t.Fatalf("path %q raw %q", got, f.got()[0].rawPath)
	}
	for _, id := range []string{"", ".", ".."} {
		if _, err := f.client.Frame(ctx, id); err == nil {
			t.Fatalf("%q: want an error", id)
		}
	}
	if len(f.got()) != 1 {
		t.Fatal("a bad id reached the API")
	}
}

func TestErrorKinds(t *testing.T) {
	cases := []struct {
		status int
		code   string
		kinds  []error
	}{
		{400, "invalid_request", []error{ErrInvalidRequest}},
		{409, "conflict", []error{ErrInvalidRequest}},
		{422, "invalid_request", []error{ErrInvalidRequest}},
		{401, "unauthenticated", []error{ErrAuthentication}},
		{403, "forbidden", []error{ErrPermissionDenied}},
		{404, "not_found", []error{ErrNotFound}},
		{410, "gone", []error{ErrNotFound}},
		{429, "quota_exceeded", []error{ErrQuotaExceeded, ErrRateLimit}},
		{429, "slow_down", []error{ErrRateLimit}},
		{500, "server_error", []error{ErrServer}},
	}
	all := []error{ErrInvalidRequest, ErrAuthentication, ErrPermissionDenied, ErrNotFound, ErrRateLimit, ErrQuotaExceeded, ErrServer}
	for _, c := range cases {
		f := newFake(t, refusal(c.status, c.code, ""))
		_, err := f.client.Film(context.Background(), "alien-1979")
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Status != c.status || apiErr.Code != c.code || apiErr.Message != "Sorry." {
			t.Fatalf("%d %s: %v", c.status, c.code, err)
		}
		if apiErr.Details["resets_at"] != "2026-12-21T00:00:00Z" {
			t.Fatalf("details %v", apiErr.Details)
		}
		for _, kind := range all {
			want := false
			for _, k := range c.kinds {
				want = want || k == kind
			}
			if errors.Is(err, kind) != want {
				t.Errorf("%d %s: errors.Is(%v) = %v", c.status, c.code, kind, !want)
			}
		}
	}
}

func TestAnAnswerThatIsNotJSON(t *testing.T) {
	f := newFake(t, answer{status: 200, body: "<html>"})
	_, err := f.client.Film(context.Background(), "alien-1979")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "unexpected_response" || apiErr.Status != 200 {
		t.Fatalf("%v", err)
	}
}

func TestBusyIsRepeatedAfterTheWaitTheAPIAsksFor(t *testing.T) {
	f := newFake(t, refusal(503, "busy", "3"), answer{body: `{"data": []}`})
	if _, err := f.client.SearchByImage(context.Background(), ImageQuery{URL: "https://example.com/a.jpg"}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(f.slept, []time.Duration{3 * time.Second}) || len(f.got()) != 2 {
		t.Fatalf("slept %v, %d requests", f.slept, len(f.got()))
	}
}

func TestGivesUp(t *testing.T) {
	f := newFake(t, refusal(429, "rate_limited", "1"))
	_, err := f.client.Film(context.Background(), "alien-1979")
	if !errors.Is(err, ErrRateLimit) || len(f.got()) != 3 {
		t.Fatalf("%v after %d requests", err, len(f.got()))
	}
	// A wait longer than allowed is not waited.
	f = newFake(t, refusal(429, "too_many_at_once", "600"))
	_, err = f.client.Film(context.Background(), "alien-1979")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.RetryAfter != 600*time.Second || len(f.got()) != 1 {
		t.Fatalf("%v after %d requests", err, len(f.got()))
	}
	// The plan is used up: no repeat.
	f = newFake(t, refusal(429, "quota_exceeded", "60"))
	_, _ = f.client.Film(context.Background(), "alien-1979")
	if len(f.got()) != 1 {
		t.Fatalf("quota_exceeded repeated: %d requests", len(f.got()))
	}
	// A POST that may have worked is not repeated.
	f = newFake(t, answer{status: 502, body: "Bad gateway"})
	_, _ = f.client.OrderClip(context.Background(), shotID, nil)
	if len(f.got()) != 1 {
		t.Fatalf("POST repeated after 502: %d requests", len(f.got()))
	}
	// A GET is.
	f = newFake(t, answer{status: 502, body: "Bad gateway"}, answer{body: `{"id": "x"}`})
	if _, err := f.client.Film(context.Background(), "alien-1979"); err != nil || len(f.got()) != 2 {
		t.Fatalf("%v after %d requests", err, len(f.got()))
	}
	// No repeats at all.
	f = newFake(t, refusal(503, "busy", "1"))
	f.client.maxRetries = 0
	_, _ = f.client.Film(context.Background(), "alien-1979")
	if len(f.got()) != 1 {
		t.Fatalf("%d requests", len(f.got()))
	}
}

func TestABrokenConnection(t *testing.T) {
	f := newFake(t, answer{broken: true}, answer{body: `{"id": "x"}`})
	if film, err := f.client.Film(context.Background(), "alien-1979"); err != nil || film.ID != "x" {
		t.Fatalf("%v", err)
	}
	f = newFake(t, answer{broken: true})
	_, err := f.client.Film(context.Background(), "alien-1979")
	var connErr *ConnectionError
	if !errors.As(err, &connErr) || len(f.got()) != 3 {
		t.Fatalf("%v after %d requests", err, len(f.got()))
	}
	if strings.Contains(err.Error(), "fs_test") {
		t.Fatal("the key is in the error")
	}
}

func TestWaitForClip(t *testing.T) {
	f := newFake(t,
		answer{body: `{"clip": {"id": "c", "status": "queued"}}`},
		answer{body: `{"clip": {"id": "c", "status": "running"}}`},
		answer{body: `{"clip": {"id": "c", "status": "done", "url": "https://cdn/c.mp4"}}`},
	)
	clip, err := f.client.WaitForClip(context.Background(), "c", &WaitOptions{Interval: time.Second})
	if err != nil || *clip.URL != "https://cdn/c.mp4" || len(f.slept) != 2 {
		t.Fatalf("%+v %v, slept %v", clip, err, f.slept)
	}
	f = newFake(t, answer{body: `{"clip": {"id": "c", "status": "failed", "error": "No video."}}`})
	_, err = f.client.WaitForClip(context.Background(), "c", nil)
	var clipErr *ClipError
	if !errors.As(err, &clipErr) || clipErr.Message != "No video." {
		t.Fatalf("%v", err)
	}
	f = newFake(t, answer{body: `{"clip": {"id": "c", "status": "running"}}`})
	_, err = f.client.WaitForClip(context.Background(), "c", &WaitOptions{Timeout: 5 * time.Second, Interval: 2 * time.Second})
	if !errors.As(err, &clipErr) || len(f.got()) != 3 {
		t.Fatalf("%v after %d requests", err, len(f.got()))
	}
}

func TestDownload(t *testing.T) {
	f := newFake(t, answer{body: "RIFF....WEBP"}, answer{status: 403, body: "no"})
	file, err := f.client.Download(context.Background(), f.server.URL+"/files/a.webp")
	if err != nil || string(file) != "RIFF....WEBP" {
		t.Fatalf("%q %v", file, err)
	}
	r := f.got()[0]
	if r.header.Get("Authorization") != "" || r.header.Get("User-Agent") != "filmstills-go/"+Version {
		t.Fatalf("headers %v", r.header)
	}
	if _, err := f.client.Download(context.Background(), f.server.URL+"/files/b.webp"); !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("%v", err)
	}
}

func TestPaginate(t *testing.T) {
	f := newFake(t,
		answer{body: `{"data": [{"id": "a"}, {"id": "b"}], "next_cursor": "p2", "query": {"text": "x"}}`},
		answer{body: `{"data": [{"id": "c"}], "next_cursor": null, "query": {"text": "x"}}`},
	)
	var ids []string
	f.client.SearchAll(context.Background(), "x", &SearchOptions{Shot: "wide"}, 0)(func(shot FoundShot, err error) bool {
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, shot.ID)
		return true
	})
	if strings.Join(ids, "") != "abc" || len(f.got()) != 2 {
		t.Fatalf("%v after %d requests", ids, len(f.got()))
	}
	if f.got()[1].query["cursor"][0] != "p2" || f.got()[1].query["shot"][0] != "wide" {
		t.Fatalf("second page %v", f.got()[1].query)
	}

	f = newFake(t, answer{body: `{"data": [{"id": "a"}, {"id": "b"}], "next_cursor": "p2", "total": 9}`})
	count := 0
	f.client.FilmsAll(context.Background(), nil, 3)(func(CatalogFilm, error) bool { count++; return true })
	if count != 3 || len(f.got()) != 2 {
		t.Fatalf("%d items after %d requests", count, len(f.got()))
	}

	f = newFake(t, refusal(404, "not_found", ""))
	var last error
	f.client.SavedAll(context.Background(), nil, 0)(func(_ SavedShot, err error) bool { last = err; return true })
	if !errors.Is(last, ErrNotFound) {
		t.Fatalf("%v", last)
	}
}

func TestTheAPIKey(t *testing.T) {
	t.Setenv("FILMSTILLS_API_KEY", " fs_env\n")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Header.Get("Authorization"))
	}))
	defer server.Close()
	client, err := New(WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	if client.apiKey != "fs_env" {
		t.Fatalf("key %q", client.apiKey)
	}

	t.Setenv("FILMSTILLS_API_KEY", "")
	if _, err := New(); err == nil || !strings.Contains(err.Error(), "FILMSTILLS_API_KEY") {
		t.Fatalf("no key: %v", err)
	}
	if _, err := New(WithAPIKey("   ")); err == nil {
		t.Fatal("a key of spaces is no key")
	}
	_, err = New(WithAPIKey("fs_secret\nmore"))
	if err == nil || strings.Contains(err.Error(), "fs_secret") {
		t.Fatalf("a key that cannot be sent: %v", err)
	}
	if _, err := New(WithAPIKey("fs_ключ")); err == nil {
		t.Fatal("a key with a letter that is not Latin")
	}
}

func TestUserAgent(t *testing.T) {
	client, err := New(WithAPIKey("fs_test"), WithUserAgent(" my-package/1.0 "))
	if err != nil || client.userAgent != "my-package/1.0 filmstills-go/"+Version {
		t.Fatalf("%q %v", client.userAgent, err)
	}
	if _, err := New(WithAPIKey("fs_test"), WithUserAgent("a\nb")); err == nil {
		t.Fatal("want an error")
	}
}

func TestContextIsCancelled(t *testing.T) {
	f := newFake(t, refusal(503, "busy", "1"))
	f.client.sleep = sleep
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.client.Film(ctx, "alien-1979"); !errors.Is(err, context.Canceled) {
		t.Fatalf("%v", err)
	}
}
