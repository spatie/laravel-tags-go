---
title: Introduction
weight: 1
---

This package offers taggable behaviour for your Laravel Go models. After the package is installed, pass your saved model directly to attach tags to it.

Laravel Tags supports [translating tags](advanced-usage/adding-translations.md), [multiple tag types](advanced-usage/using-types.md) and [sorting tags](advanced-usage/sorting-tags.md).

Here are some code examples:

```go
func tagPost(ctx context.Context, post *Post) error {
	return tags.Attach(ctx, post, tags.Names("tag", "tag2"))
}
```

To replace its tags:

```go
func syncPostTags(ctx context.Context, post *Post) error {
	return tags.Sync(ctx, post, tags.Names("tag1", "tag2"))
}
```

Import `context` and `github.com/spatie/laravel-tags-go`. `Post` is your saved application model. See [using tags](basic-usage/using-tags.md) for native relationships and [retrieving tagged models](basic-usage/retrieving-tagged-models.md) for query filtering.

`SyncWithType`, `Detach`, `DetachAll` and `HasTag` also accept the model directly. See [using types](advanced-usage/using-types.md), [adding translations](advanced-usage/adding-translations.md) and [sorting tags](advanced-usage/sorting-tags.md) for more examples.
