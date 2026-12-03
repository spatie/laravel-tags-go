# Add tags and taggable behaviour to Laravel Go models

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-tags-go?style=flat-square)](https://github.com/spatie/laravel-tags-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-tags-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-tags-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-tags-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-tags-go)

This package offers taggable behaviour for your Laravel Go models. It supports translating tags, multiple tag types and sorting tags.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-tags-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-tags-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

Translation support uses [Translatable Go](https://github.com/spatie/laravel-translatable-go) v0.1.1, installed automatically as a Go module dependency.

```sh
go get github.com/spatie/laravel-tags-go@v0.1.2
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
	"github.com/spatie/laravel-tags-go"
	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{tags.New()},
	}
}
```

Register your application's database driver and run `laravel migrate` to create the `tags` and `taggables` tables. Registration does not run migrations.

## Usage

Declare a native relationship on your application model:

```go
type Post struct {
	ID   int64      `json:"id"`
	Tags []tags.Tag `json:"tags,omitzero" model:"morph_to_many,name=taggable"`
}
```

Attach tags to a saved model, then load its relationship:

```go
func tagPost(ctx context.Context, post *Post) error {
	if err := tags.Attach(ctx, post, tags.Names("Go", "Web development")); err != nil {
		return err
	}
	return model.Load(ctx, post, "tags")
}
```

Import `context`, `github.com/spatie/laravel-tags-go` and `go.laravel.com/model`. After loading the relationship, read the tags from `post.Tags`.

`Sync`, `SyncWithType`, `Detach`, `DetachAll` and `HasTag` also take the model directly:

```go
func replacePostTags(ctx context.Context, post *Post) error {
	return tags.Sync(ctx, post, tags.Names("Go", "Laravel"))
}

func removePostTag(ctx context.Context, post *Post) error {
	return tags.Detach(ctx, post, tags.Names("Laravel"))
}
```

By syncing tags, only the given tags remain attached to the model. Use `SyncWithType` to sync one type without detaching tags of other types. `DetachAll` removes all assignments without deleting the tags themselves.

You can also [retrieve tagged models](docs/basic-usage/retrieving-tagged-models.md), [translate tags](docs/advanced-usage/adding-translations.md) and [use your own tag model](docs/advanced-usage/using-your-own-tag-model.md).

See the [documentation](https://spatie.be/docs/laravel-tags-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [Original package contributors](https://github.com/spatie/laravel-tags/graphs/contributors)
- [All Contributors](https://github.com/spatie/laravel-tags-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
