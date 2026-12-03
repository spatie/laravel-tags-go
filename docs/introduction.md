---
title: Introduction
weight: 1
---

This package adds taggable behaviour to your Laravel Go models. Identify a saved model with its morph alias and numeric key to attach tags to it.

Laravel Tags supports [translating tags](advanced-usage/adding-translations.md), [multiple tag types](advanced-usage/using-types.md) and [sorting tags](advanced-usage/sorting-tags.md).

Here are some code examples:

```go
manager := tags.From(ctx)
owner := tags.Owner{Type: "posts", ID: post.ID}

err := manager.Attach(ctx, owner, tags.Names("tag", "tag2"), tags.Selection{})
if err != nil {
    return err
}

err = manager.Sync(ctx, owner, tags.Names("tag1", "tag2"), tags.Selection{})
if err != nil {
    return err
}

query, err := manager.Filter(ctx, model.Query[Post](), "posts.id", "posts",
    tags.Names("tag1", "tag2"), tags.Selection{}, tags.All)
if err != nil {
    return err
}
posts, err := query.Get(ctx)
```

## Differences from PHP

Go has no Eloquent traits or attribute mutators. Create the owner first, then attach tags in the same `db.Transaction` when both writes must succeed together. Call `DetachAll` from the owner's native `Deleting` hook for automatic cleanup. Bulk deletes bypass that hook.

Use the manager's `Create` and `Save` methods to generate localized slugs and initial order. Direct ORM and bulk writes bypass tag preparation. Custom native model hooks still run when the manager writes models.

The default schema uses numeric keys on one database connection. Custom tables, numeric key columns, model fields and pivot behavior are supported through an adapter and custom migrations. UUID and string keys require a different storage adapter and are not supported by this release's API.

Names cannot be blank. Name and slug lookup uses the exact requested locale, without fallback. Slugs use Laravel Go's ASCII transliteration, which can differ from PHP's transliteration tables for some languages. Configure a slugger when exact imported slugs matter.

`FindOrCreate` avoids duplicates within a batch and reuses existing matches. Like the PHP schema, translated JSON maps have no database-wide unique constraint. Concurrent writers may create duplicate names. Serialize writes at the application boundary when you require strict uniqueness.
