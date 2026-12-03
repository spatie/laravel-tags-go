---
title: Introduction
weight: 1
---

This package adds taggable behaviour to your Laravel Go models. Pass your saved model directly to attach tags to it.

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

`SyncWithType`, `Detach`, `DetachAll` and `HasTag` also accept the model directly. They retain configured locales, selections and pivot behavior. Keep `For` for reusable operations, ordered queries and custom tag managers.

## Differences from PHP

Go has no Eloquent traits or attribute mutators. Create the owner first, then attach tags in the same `db.Transaction` when both writes must succeed together. Call `DetachAll` from the owner's native `Deleting` hook for automatic cleanup. Bulk deletes bypass that hook.

Use the manager's `Create` and `Save` methods to generate localized slugs and initial order. Direct ORM and bulk writes bypass tag preparation. Custom native model hooks still run when the manager writes models.

The default schema uses numeric keys on one database connection. Custom tables, numeric key columns, model fields and pivot behavior are supported through an adapter and custom migrations. UUID and string keys require a different storage adapter and are not supported by this release's API.

Names cannot be blank. Name and slug lookup uses the exact requested locale, without fallback. Slugs use Laravel Go's ASCII transliteration, which can differ from PHP's transliteration tables for some languages. Configure a slugger when exact imported slugs matter.

`FindOrCreate` avoids duplicates within a batch and reuses existing matches. Like the PHP schema, translated JSON maps have no database-wide unique constraint. Concurrent writers may create duplicate names. Serialize writes at the application boundary when you require strict uniqueness.
