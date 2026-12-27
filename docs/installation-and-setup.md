---
title: Installation and setup
weight: 4
---

## Upgrading to v0.1.5

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

You can install the package with Go:

```sh
go get github.com/spatie/laravel-tags-go@v0.1.5
```

Add the package to `Packages` in `bootstrap/app.go`:

```go
func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{tags.New()},
		Drivers:  []db.Driver{sqlite.Driver},
	}
}
```

The imports above are `github.com/spatie/laravel-tags-go`, `go.laravel.com`, `go.laravel.com/db` and `go.laravel.com/db/sqlite`. Select PostgreSQL or MySQL instead when appropriate. No database driver is registered by this package.

After configuring `DATABASE_URL`, create the `tags` and `taggables` tables by running the migrations:

```sh
laravel migrate
```

Set `Migrate` to false when reusing existing tables or registering your own migrations. The default schema uses numeric model keys.

You can optionally customize the configuration in Go:

```go
func tagOptions() laravel.Options {
	return laravel.Options{Packages: []laravel.Package{
		tags.New(func(c *tags.Config) {
			c.Locale = "nl"
			c.Table = "taggables"
			c.MorphName = "taggable"
			c.Slugger = func(name, locale string) string {
				return str.Slug(str.ASCII(name))
			}
		}),
	}}
}
```

`str` is `go.laravel.com/str`. You can also set `TAGS_LOCALE`, `TAGS_TABLE` and `TAGS_MORPH_NAME` in your environment. The configuration callback takes precedence.

See [using your own tag model](advanced-usage/using-your-own-tag-model.md) to customize the tag model or pivot store.
