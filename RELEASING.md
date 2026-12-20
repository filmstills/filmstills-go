# Releasing

A release is needed when the API changes (`openapi.json`) or the client itself does, not with every release of the site.

1. `go run ./internal/gen/generate -fetch` takes the live API description and rewrites `types.go`. Tests fail until new methods and parameters are added to `client.go`.
2. Raise `Version` in `version.go` and describe the change in `CHANGELOG.md` (a test checks that the version has its section).
3. Check every method against the live API with a key of your own (it spends calls of the plan, and searches go into the statistics unless the key is an admin's): `FILMSTILLS_API_KEY=… go run -tags prodcheck ./internal/prodcheck`.
4. Merge to `main`, then push the tag: `git tag v0.1.1 && git push origin v0.1.1`.

There is no registry to publish to: Go takes the module from the tag. To make the new version show at once on [pkg.go.dev](https://pkg.go.dev/github.com/filmstills/filmstills-go), ask the Go proxy for it:

```bash
curl https://proxy.golang.org/github.com/filmstills/filmstills-go/@v/v0.1.1.info
```

A tag is never moved or deleted once pushed: the proxy keeps the first copy forever. A mistake gets a new version.

A version 2 or later would need the path `github.com/filmstills/filmstills-go/v2`; stay below 1.0 or on 1.x while the API allows it.
