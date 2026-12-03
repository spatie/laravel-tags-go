---
title: Installation and setup
weight: 4
---

You can install the package with Go:

```sh
go get github.com/spatie/laravel-tags-go@v0.1.2
```

Add the package to `Packages` in `bootstrap/app.go`:

```go
laravel.Options{
    Packages: []laravel.Package{tags.New()},
    Drivers: []db.Driver{sqlite.Driver},
}
```

The imports above are `github.com/spatie/laravel-tags-go`, `go.laravel.com`, `go.laravel.com/db` and `go.laravel.com/db/sqlite`. Select PostgreSQL or MySQL instead when appropriate. No database driver is registered by this package.

After configuring `DATABASE_URL`, create the `tags` and `taggables` tables by running the migrations:

```sh
laravel migrate
```

The package registers forward-only migrations. No schema changes happen during application registration. Existing PHP tables do not need to be recreated. Set `Migrate` to false when reusing them or registering your own schema.

You can optionally customize the configuration in Go:

```go
tags.New(func(c *tags.Config) {
    c.Locale = "nl"
    c.Translations.FallbackLocale = "en"
    c.Table = "taggables"
    c.MorphName = "taggable"
    c.Migrate = true
    c.Slugger = func(name, locale string) string {
        return str.Slug(str.ASCII(name))
    }
})
```

`str` is `go.laravel.com/str`. The default slugger also replaces `@` with `at`. `TAGS_LOCALE`, `TAGS_TABLE` and `TAGS_MORPH_NAME` supply environment defaults. Configuration callbacks run afterward and take precedence. A package value can be reused across isolated applications without sharing its manager state.

Use `NewFor` to select a custom tag model and `Config.Pivots` for a custom pivot store. Do not register a second manager to override the first one. Laravel Go v0.1.0 returns the first service with a matching type.
