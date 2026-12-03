---
title: Using tags
weight: 1
---

To make a Laravel Go model taggable, declare its tags relationship:

```go
type Post struct {
	ID   int64      `json:"id"`
	Tags []tags.Tag `json:"tags,omitzero" model:"morph_to_many,name=taggable"`
}
```

Import `context`, `github.com/spatie/laravel-tags-go` and `go.laravel.com/model` for the examples below. Save the model before attaching tags. If existing assignments use a different morph name, implement `MorphName() string` on your model to match it.

## Attaching tags

Here's how you can add some tags:

```go
func attachTags(ctx context.Context, post *Post) error {
	return tags.Attach(ctx, post, tags.Names("tag 1", "tag 2", "tag 3"))
}
```

The tags are stored in the `tags` table. Existing tags are reused and a model has each tag attached only once.

## Detaching tags

Here's how tags can be detached:

```go
func detachTags(ctx context.Context, post *Post) error {
	return tags.Detach(ctx, post, tags.Names("tag 1", "tag 2"))
}

func detachAllTags(ctx context.Context, post *Post) error {
	return tags.DetachAll(ctx, post)
}
```

Detaching does not delete the tags. You can also pass saved tag IDs with `[]tags.Ref{{ID: tag.ID}}`.

## Syncing tags

By syncing tags, only the tags given remain attached to the model. All other tags on the model are detached.

```go
func syncTags(ctx context.Context, post *Post) error {
	return tags.Sync(ctx, post, tags.Names("tag 2", "tag 3"))
}
```

Use `SyncWithType` to preserve tags of other types.

## Managing tags

Tags are stored in the `tags` table and can be managed with the included manager:

```go
func manageTag(ctx context.Context) error {
	manager := tags.From(ctx)
	tag, err := manager.Create(ctx, map[string]string{"en": "my tag"}, nil)
	if err != nil {
		return err
	}
	tag.Name.V["en"] = "another tag"
	if err := manager.Save(ctx, &tag); err != nil {
		return err
	}
	found, err := manager.Find(ctx, "another tag", tags.Selection{})
	if err != nil {
		return err
	}
	return manager.Delete(ctx, &found)
}
```

Use `FindOrCreate` to create tags that don't exist yet. Create and save tags through the manager to generate their translated slugs and initial order.

## Finding tags

You can find all tags containing a specific value:

```go
func findTags(ctx context.Context) ([]tags.Tag, error) {
	return tags.From(ctx).Containing("on", tags.Selection{AnyType: true}).Get(ctx)
}
```

This matches `one`, `another-one` and `another-ONE-with-different-casing`, but not `two`.

## Getting types

You can fetch all registered tag types with `Types`:

```go
func tagTypes(ctx context.Context) ([]*string, error) {
	return tags.From(ctx).Types(ctx)
}
```

A nil type represents tags without a type.

## Checking if a model has a tag

You can check if a model has a specific tag using `HasTag`:

```go
func hasTag(ctx context.Context, post *Post) (bool, error) {
	return tags.HasTag(ctx, post, tags.Ref{Name: "tag 1"})
}

func hasTypedTag(ctx context.Context, post *Post) (bool, error) {
	kind := "some_type"
	return tags.HasTag(ctx, post, tags.Ref{Name: "tag 1"}, tags.Selection{Type: &kind})
}
```

Unlike PHP's loaded-collection check, this checks the stored assignments.

## Reading tags

Load the relationship before reading `post.Tags`:

```go
func loadTags(ctx context.Context, post *Post) error {
	return model.Load(ctx, post, "tags")
}
```

Use `tags.For(ctx, post)` to reuse bound operations or query attached tags in display order. To remove assignments when deleting a model, call `tags.DetachAll` from its `Deleting` hook. Bulk deletes do not run model hooks.
