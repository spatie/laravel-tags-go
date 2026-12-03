---
title: Using types
weight: 2
---

In your application you might want multiple collections of tags. For example, you might want one group for your `News` model and another for your `BlogPost` model.

To create separate collections of tags, use tag types:

```go
func newsTags(ctx context.Context) ([]tags.Tag, error) {
	kind := "newsTag"
	return tags.From(ctx).FindOrCreate(ctx, tags.Names("headline"), tags.Selection{Type: &kind})
}
```

In addition to names, the assignment methods accept saved tag IDs:

```go
func attachSavedTag(ctx context.Context, post *Post, tag tags.Tag) error {
	return tags.Attach(ctx, post, []tags.Ref{{ID: tag.ID}})
}
```

In addition to `Sync`, `SyncWithType` syncs tags on a per-type basis:

```go
func syncTypedTags(ctx context.Context, post *Post) error {
	first, second := "firstType", "secondType"
	if err := tags.SyncWithType(ctx, post, tags.Names("tagA", "tagB"), tags.Selection{Type: &first}); err != nil {
		return err
	}
	return tags.SyncWithType(ctx, post, tags.Names("tagC", "tagD"), tags.Selection{Type: &second})
}
```

This preserves tags of other types. A nil type selects only tags without a type.

To get all tags with a specific type:

```go
func firstTypeTags(ctx context.Context) ([]tags.Tag, error) {
	kind := "firstType"
	return tags.From(ctx).Query(tags.Selection{Type: &kind}).Get(ctx)
}
```

To get only the model's tags with a specific type:

```go
func postTagsWithType(ctx context.Context, post *Post) ([]tags.Tag, error) {
	tagged, err := tags.For(ctx, post)
	if err != nil {
		return nil, err
	}
	kind := "firstType"
	return tagged.Query(tags.Selection{Type: &kind}).Get(ctx)
}
```
