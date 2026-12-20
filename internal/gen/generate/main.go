// Command generate rewrites types.go from openapi.json. Run it from the root of the module:
//
//	go run ./internal/gen/generate          rewrite the file
//	go run ./internal/gen/generate -check   fail when it is out of date
//	go run ./internal/gen/generate -fetch   download the live API description first
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/filmstills/filmstills-go/internal/gen"
)

const specURL = "https://filmstills.io/docs/api/openapi.json"

func main() {
	fetch := flag.Bool("fetch", false, "download the live API description into openapi.json first")
	check := flag.Bool("check", false, "fail when types.go is out of date, write nothing")
	flag.Parse()
	if err := run(*fetch, *check); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(fetch, check bool) error {
	if fetch {
		if err := download(); err != nil {
			return err
		}
	}
	spec, err := os.ReadFile("openapi.json")
	if err != nil {
		return err
	}
	text, err := gen.Generate(spec)
	if err != nil {
		return err
	}
	old, _ := os.ReadFile("types.go")
	if bytes.Equal(old, text) {
		return nil
	}
	if check {
		return fmt.Errorf("types.go is out of date: run go run ./internal/gen/generate")
	}
	fmt.Println("wrote types.go")
	return os.WriteFile("types.go", text, 0o644)
}

func download() error {
	client := &http.Client{Timeout: 30 * time.Second}
	request, err := http.NewRequest(http.MethodGet, specURL, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "filmstills-go-codegen")
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %d", specURL, response.StatusCode)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, body, "", "  "); err != nil {
		return fmt.Errorf("%s: %w", specURL, err)
	}
	pretty.WriteString("\n")
	return os.WriteFile("openapi.json", pretty.Bytes(), 0o644)
}
