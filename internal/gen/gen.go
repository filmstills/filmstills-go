// Package gen writes types.go from openapi.json: the options of each method and the answers of the API.
package gen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"io"
	"strings"
)

// object is a JSON object that keeps the order of its keys, so the fields come out in the order of the API.
type object struct {
	keys   []string
	values map[string]any
}

func (o *object) get(key string) any {
	if o == nil {
		return nil
	}
	return o.values[key]
}

func (o *object) obj(key string) *object {
	value, _ := o.get(key).(*object)
	return value
}

func (o *object) str(key string) string {
	value, _ := o.get(key).(string)
	return value
}

func (o *object) list(key string) []any {
	value, _ := o.get(key).([]any)
	return value
}

func parse(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := parseValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("openapi.json: more than one value")
	}
	return value, nil
}

func parseValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch token {
	case json.Delim('{'):
		result := &object{values: map[string]any{}}
		for decoder.More() {
			key, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			value, err := parseValue(decoder)
			if err != nil {
				return nil, err
			}
			result.keys = append(result.keys, key.(string))
			result.values[key.(string)] = value
		}
		_, err := decoder.Token()
		return result, err
	case json.Delim('['):
		result := []any{}
		for decoder.More() {
			value, err := parseValue(decoder)
			if err != nil {
				return nil, err
			}
			result = append(result, value)
		}
		_, err := decoder.Token()
		return result, err
	}
	return token, nil
}

// Name turns an API name such as thumbnail_url into a Go one: ThumbnailURL.
func Name(name string) string {
	var out strings.Builder
	for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == '_' || r == '-' }) {
		switch part {
		case "id", "url":
			out.WriteString(strings.ToUpper(part))
		default:
			out.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}
	return out.String()
}

type generator struct {
	out    strings.Builder
	extra  []string // named types for objects inside objects, written after their parent
	schema *object
}

// kinds lists the types of a schema, null included: "type": ["string", "null"], or anyOf with a $ref.
func kinds(schema *object) (ref string, types []string, nullable bool) {
	if any := schema.list("anyOf"); any != nil {
		for _, item := range any {
			part := item.(*object)
			if r := part.str("$ref"); r != "" {
				ref = r[strings.LastIndex(r, "/")+1:]
				continue
			}
			_, more, null := kinds(part)
			types = append(types, more...)
			nullable = nullable || null
		}
		return ref, types, nullable
	}
	if r := schema.str("$ref"); r != "" {
		return r[strings.LastIndex(r, "/")+1:], nil, false
	}
	switch value := schema.get("type").(type) {
	case string:
		types = []string{value}
	case []any:
		for _, item := range value {
			types = append(types, item.(string))
		}
	}
	var rest []string
	for _, kind := range types {
		if kind == "null" {
			nullable = true
		} else {
			rest = append(rest, kind)
		}
	}
	return ref, rest, nullable
}

// goType gives the Go type of an answer field. Null and absent become a pointer, except for slices and maps.
func (g *generator) goType(schema *object, owner string, optional bool) (string, error) {
	ref, types, nullable := kinds(schema)
	pointer := nullable || optional
	if ref != "" {
		if len(types) > 0 {
			return "", fmt.Errorf("%s: a $ref together with other types", owner)
		}
		if pointer {
			return "*" + ref, nil
		}
		return ref, nil
	}
	if len(types) != 1 {
		return "", fmt.Errorf("%s: %d types, the generator knows one", owner, len(types))
	}
	var base string
	switch types[0] {
	case "string":
		base = "string"
	case "integer":
		base = "int"
	case "number":
		base = "float64"
	case "boolean":
		base = "bool"
	case "array":
		item, err := g.goType(schema.obj("items"), strings.TrimSuffix(owner, "s"), false)
		if err != nil {
			return "", err
		}
		return "[]" + item, nil
	case "object":
		if schema.obj("properties") == nil {
			return "map[string]any", nil
		}
		if err := g.object(owner, schema); err != nil {
			return "", err
		}
		base = owner
	default:
		return "", fmt.Errorf("%s: unknown type %q", owner, types[0])
	}
	// A string that is absent reads as empty; null and absent differ for numbers and objects.
	if base == "string" && optional && !nullable {
		return base, nil
	}
	if base == "bool" && optional && !nullable {
		return base, nil
	}
	if pointer {
		return "*" + base, nil
	}
	return base, nil
}

func comment(text, pad string) string {
	if text == "" {
		return ""
	}
	return pad + "// " + strings.ReplaceAll(strings.TrimSpace(text), "\n", "\n"+pad+"// ") + "\n"
}

func enumNote(schema *object) string {
	values := schema.list("enum")
	if values == nil && schema.obj("items") != nil {
		values = schema.obj("items").list("enum")
	}
	var words []string
	for _, value := range values {
		if text, ok := value.(string); ok {
			words = append(words, text)
		}
	}
	if len(words) == 0 {
		return ""
	}
	return "One of: " + strings.Join(words, ", ") + "; new values may come."
}

func join(parts ...string) string {
	var kept []string
	for _, part := range parts {
		if part != "" {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, " ")
}

// object writes a struct for an answer.
func (g *generator) object(name string, schema *object) error {
	var body strings.Builder
	required := map[string]bool{}
	for _, item := range schema.list("required") {
		required[item.(string)] = true
	}
	properties := schema.obj("properties")
	for _, field := range properties.keys {
		value := properties.obj(field)
		kind, err := g.goType(value, name+Name(field), !required[field])
		if err != nil {
			return err
		}
		tag := field
		if !required[field] {
			tag += ",omitempty"
		}
		body.WriteString(comment(join(value.str("description"), enumNote(value)), "\t"))
		fmt.Fprintf(&body, "\t%s %s `json:%q`\n", Name(field), kind, tag)
	}
	text := comment(schema.str("description"), "")
	if text == "" {
		text = fmt.Sprintf("// %s is a part of an answer of the API.\n", name)
	}
	g.extra = append(g.extra, fmt.Sprintf("%stype %s struct {\n%s}\n", text, name, body.String()))
	return nil
}

type field struct {
	name   string
	schema *object
	text   string
}

// options writes the options of a method: zero values are not sent.
func (g *generator) options(name, text string, fields []field) error {
	var body, pairs strings.Builder
	for _, f := range fields {
		goName := Name(f.name)
		_, types, _ := kinds(f.schema)
		if len(types) != 1 {
			return fmt.Errorf("%s.%s: %d types", name, f.name, len(types))
		}
		var kind, check, value string
		switch {
		case f.name == "color":
			kind, check, value = "[]string", "len(o.%s) > 0", `strings.Join(o.%s, ",")`
		case types[0] == "string":
			kind, check, value = "string", `o.%s != ""`, "o.%s"
		case types[0] == "integer":
			kind, check, value = "int", "o.%s != 0", "strconv.Itoa(o.%s)"
		case types[0] == "number":
			// Zero is a real value here (the first second of a film), so unset is nil.
			kind, check, value = "*float64", "o.%s != nil", "strconv.FormatFloat(*o.%s, 'f', -1, 64)"
		case types[0] == "boolean":
			// Every flag of the API is off by default: false is the same as not sent.
			kind, check, value = "bool", "o.%s", "strconv.FormatBool(o.%s)"
		default:
			return fmt.Errorf("%s.%s: type %s", name, f.name, types[0])
		}
		description := f.text
		if f.name == "color" {
			description = join(description, "Two colors are sent joined by a comma.")
		} else if f.schema.list("enum") != nil {
			description = join(description, strings.TrimSuffix(enumNote(f.schema), "; new values may come.")+".")
		}
		body.WriteString(comment(description, "\t"))
		fmt.Fprintf(&body, "\t%s %s `json:\"%s,omitempty\"`\n", goName, kind, f.name)
		fmt.Fprintf(&pairs, "\tif "+check+" {\n\t\tp = append(p, pair{%q, "+value+"})\n\t}\n", goName, f.name, goName)
	}
	fmt.Fprintf(&g.out, "// %s %s\ntype %s struct {\n%s}\n\n", name, text, name, body.String())
	fmt.Fprintf(&g.out, "func (o *%s) pairs() []pair {\n\tif o == nil {\n\t\treturn nil\n\t}\n\tvar p []pair\n%s\treturn p\n}\n\n", name, pairs.String())
	return nil
}

func (g *generator) operation(path, method string) (*object, error) {
	operation := g.schema.obj("paths").obj(path).obj(method)
	if operation == nil {
		return nil, fmt.Errorf("openapi.json has no %s %s", strings.ToUpper(method), path)
	}
	return operation, nil
}

func (g *generator) query(path string, skip ...string) ([]field, error) {
	operation, err := g.operation(path, "get")
	if err != nil {
		return nil, err
	}
	var fields []field
	for _, item := range operation.list("parameters") {
		parameter := item.(*object)
		if parameter.str("in") != "query" || contains(skip, parameter.str("name")) {
			continue
		}
		fields = append(fields, field{parameter.str("name"), parameter.obj("schema"), parameter.str("description")})
	}
	return fields, nil
}

func (g *generator) body(path, method string, skip ...string) ([]field, error) {
	operation, err := g.operation(path, method)
	if err != nil {
		return nil, err
	}
	properties := operation.obj("requestBody").obj("content").obj("application/json").obj("schema").obj("properties")
	if properties == nil {
		return nil, fmt.Errorf("%s %s: no JSON body", strings.ToUpper(method), path)
	}
	var fields []field
	for _, name := range properties.keys {
		if !contains(skip, name) {
			value := properties.obj(name)
			fields = append(fields, field{name, value, value.str("description")})
		}
	}
	return fields, nil
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// Generate returns the text of types.go for this openapi.json.
func Generate(spec []byte) ([]byte, error) {
	root, err := parse(spec)
	if err != nil {
		return nil, fmt.Errorf("openapi.json: %w", err)
	}
	schema, ok := root.(*object)
	if !ok {
		return nil, fmt.Errorf("openapi.json is not an object")
	}
	g := &generator{schema: schema}
	g.out.WriteString("// Code generated from openapi.json by internal/gen; DO NOT EDIT.\n\npackage filmstills\n\n")
	g.out.WriteString("import (\n\t\"strconv\"\n\t\"strings\"\n)\n\n")
	fmt.Fprintf(&g.out, "// APIVersion is the version of the API description this client was made from.\nconst APIVersion = %q\n\n", schema.obj("info").str("version"))

	options := []struct {
		name, text, path, method string
		skip                     []string
	}{
		{"SearchOptions", "narrow Client.Search.", "/search", "get", []string{"q"}},
		{"ImageSearchOptions", "narrow Client.SearchByImage.", "/search/image", "post", []string{"url"}},
		{"LinesOptions", "narrow Client.Lines.", "/lines", "get", []string{"q"}},
		{"SimilarOptions", "narrow Client.Similar.", "/frames/{id}/similar", "get", nil},
		{"FrameOptions", "ask Client.Frame for the people in the shot.", "/frames/{id}", "get", nil},
		{"ClipOptions", "shape the clip of Client.OrderClip.", "/frames/{id}/clips", "post", nil},
		{"FilmsOptions", "narrow and order Client.Films.", "/films", "get", nil},
		{"FilmFramesOptions", "page Client.FilmFrames.", "/films/{slug}/frames", "get", nil},
		{"SavedOptions", "narrow Client.Saved.", "/saved", "get", nil},
	}
	for _, o := range options {
		var fields []field
		if o.method == "get" {
			fields, err = g.query(o.path, o.skip...)
		} else {
			fields, err = g.body(o.path, o.method, o.skip...)
		}
		if err != nil {
			return nil, err
		}
		if err := g.options(o.name, o.text, fields); err != nil {
			return nil, err
		}
	}

	schemas := schema.obj("components").obj("schemas")
	names := append([]string(nil), schemas.keys...)
	if len(names) == 0 {
		return nil, fmt.Errorf("openapi.json has no components.schemas")
	}
	for _, name := range names {
		if name == "Error" {
			continue
		}
		if err := g.object(name, schemas.obj(name)); err != nil {
			return nil, err
		}
		// The parent first, then the objects inside it.
		parent := g.extra[len(g.extra)-1]
		inner := g.extra[:len(g.extra)-1]
		g.out.WriteString(parent + "\n")
		for _, text := range inner {
			g.out.WriteString(text + "\n")
		}
		g.extra = nil
	}

	formatted, err := format.Source([]byte(g.out.String()))
	if err != nil {
		return nil, fmt.Errorf("the generated code does not compile: %w", err)
	}
	return formatted, nil
}
