---
title: Using tags
weight: 1
---

Declare a native relationship on your model, without embedding a base model or a stateful trait:

```go
type Post struct {
    ID   int64      `json:"id"`
    Tags []tags.Tag `json:"tags,omitzero" model:"morph_to_many,name=taggable"`
}
```

The native morph alias is `post` by default. Add `func (Post) MorphName() string { return "posts" }` if existing rows use `posts`. Two model types can have the same numeric ID without sharing tags. The package uses the native primary key, never a custom route key, and rejects nil or unsaved models.

Pass a saved model directly to `Attach`, `Sync`, `SyncWithType`, `Detach`, `DetachAll` or `HasTag` for a single operation. Bind it once when reusing operations or building ordered queries:

```go
tagged, err := tags.For(ctx, &post)
if err != nil {
    return err
}
```

A custom manager uses `tags.FromFor[CustomTag](ctx).For(&post)`. Its model adapter, slugger and pivot store still handle every operation. The explicit `Owner` and manager methods remain available for low-level integrations.

## Attaching tags

Here's how you can add some tags:

```go
if err := tags.Attach(ctx, &post, tags.Names("tag 1")); err != nil {
    return err
}
return tagged.Attach(ctx, tags.Names("tag 2", "tag 3"))
```

The tags are stored in the `tags` table. Existing names or slugs are reused, and a model has each tag attached only once. Mix saved tags with names using `[]tags.Ref{{ID: tag.ID}, {Name: "tag 4"}}`. A nonzero ID takes precedence over the name.

## Reading the relationship

```go
func loadTags(ctx context.Context, post *Post) ([]tags.Tag, error) {
    if err := model.Load(ctx, post, "tags"); err != nil {
        return nil, err
    }
    return post.Tags, nil
}
```

For eager loading or a relationship query, return the result and error from a function:

```go
func postsWithTags(ctx context.Context) ([]Post, error) {
    return model.Query[Post]().With("tags").Get(ctx)
}

func relatedTags(ctx context.Context, post *Post) ([]tags.Tag, error) {
    return model.Related[tags.Tag](post, "tags").Get(ctx)
}
```

Relationships never lazy-load. Native reads include every namespace. Use `tagged.Query().Get(ctx)` for display ordering, or `tagged.Query(tags.Selection{Type: &kind}).Get(ctx)` for one namespace. Match relationship tags to custom tables, morph prefixes and tag models. Native ORM reads cannot use arbitrary `PivotStore` implementations, so use `tagged.Query` when the store has extra visibility rules.

## Detaching tags

Here's how tags can be detached:

```go
return tags.Detach(ctx, &post, tags.Names("tag 1", "tag 2"))
```

Unknown names are ignored. Unknown nonzero IDs return a `db.NotFoundError`. Detaching does not delete tags. `tags.DetachAll(ctx, &post)` removes every assignment for that model. Bound methods such as `tagged.DetachAll(ctx)` remain available.

## Syncing tags

By syncing tags, the package makes sure only the tags given are attached to the model. All other tags, including typed tags, are detached.

```go
return tags.Sync(ctx, &post, tags.Names("tag 2", "tag 3"))
```

An empty list clears all assignments. Use `SyncWithType` to preserve other namespaces. All newly created tags and pivot changes roll back together when an operation fails, including failures from a custom pivot store.

## Managing tags

Tags are stored in the `tags` table and can be managed with the manager:

```go
manager := tags.From(ctx)
tag, err := manager.Create(ctx, map[string]string{"en": "my tag"}, nil)
if err != nil {
    return err
}
tag.Name.V["en"] = "another tag"
if err := manager.Save(ctx, &tag); err != nil {
    return err
}

found, err := manager.Find(ctx, "another-tag", tags.Selection{})
if err != nil {
    return err
}
return manager.Delete(ctx, &found)
```

`FindOrCreate(ctx, tags.Names("one", "two"), tags.Selection{})` resolves a batch, preserves input order and reuses repeated names. `Matching([]string{"one"}, tags.Selection{AnyType: true}).Get(ctx)` finds names or slugs in every namespace without creating tags.

## Finding tags

You can find all tags containing a specific value:

```go
found, err := manager.Containing("on", tags.Selection{AnyType: true}).Get(ctx)
```

This matches `one`, `another-one` and `another-ONE-with-different-casing`, but not `two`. The search is case-insensitive. `%` and `_` are SQL wildcards, and values are bound parameters.

## Getting types

Fetch all registered tag types with `manager.Types(ctx)`. The result contains distinct `*string` values, including nil for the untyped namespace. Non-null types are alphabetical. SQL dialects differ in where they sort NULL.

## Checking if a model has a tag

```go
has, err := tags.HasTag(ctx, &post, tags.Ref{Name: "tag 1"})
```

You can pass an ID instead, or set `Selection.Type` to check a specific type. Unlike PHP's loaded-collection check, this checks the stored assignments and accepts either the localized name or slug.

## Creating and deleting owners

Create the model first, then attach tags in one `db.Transaction` when creation must be atomic. There is no attribute mutator or hidden queue for unsaved models. To detach tags when a model is deleted, add a native hook:

```go
func (post *Post) Deleting(ctx context.Context) error {
    return tags.DetachAll(ctx, post)
}
```

Bulk deletes bypass native model hooks. Tag deletion cascades to assignments in the standard schema.
