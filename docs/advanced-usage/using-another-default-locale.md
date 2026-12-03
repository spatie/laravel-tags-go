---
title: Using another default locale
weight: 7
---

Imagine a multilingual application whose admin section uses English, but whose tags should be input in Dutch by default. Set the tag locale independently:

```go
func dutchTags() laravel.Options {
	return laravel.Options{Packages: []laravel.Package{
		tags.New(func(c *tags.Config) {
			c.Locale = "nl"
		}),
	}}
}
```

You can also set `TAGS_LOCALE=nl`. The configuration callback takes precedence over the environment. `Selection{Locale: "fr"}` overrides the locale for an individual operation without changing shared application state.

Import `github.com/spatie/laravel-tags-go` and alias `go.laravel.com` as `laravel`. The default locale is English.
