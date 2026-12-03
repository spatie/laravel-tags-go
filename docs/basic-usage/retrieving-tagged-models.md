---
title: Retrieving tagged models
weight: 2
---

The package provides `Filter` with `Any` and `All` modes to help you find models with certain tags. Set `AnyType` to find tags across all types.

### With any tags

The `Any` mode returns models that have one or more of the given tags attached. Without a type, it only looks for tags that have no type:

```go
func postsWithAnyTags(ctx context.Context) ([]Post, error) {
	query, err := tags.From(ctx).Filter(ctx, model.Query[Post](), "posts.id", "post",
		tags.Names("tag 1", "tag 2"), tags.Selection{}, tags.Any)
	if err != nil {
		return nil, err
	}
	return query.Get(ctx)
}
```

`posts.id` is the qualified model key and `post` is its morph name. Use the names declared by your model. Set `Selection.Type` to look for tags with a specific type.

### With all tags

The `All` mode returns only models that have all the given tags attached. A non-existing tag, or a correct name with the wrong type, returns no models:

```go
func postsWithAllTags(ctx context.Context) ([]Post, error) {
	query, err := tags.From(ctx).Filter(ctx, model.Query[Post](), "posts.id", "post",
		tags.Names("tag 1", "tag 2"), tags.Selection{}, tags.All)
	if err != nil {
		return nil, err
	}
	return query.Get(ctx)
}
```

### With any tags of any type

Use `AnyType` to find models with one or more of the given tags, without restricting names to a type:

```go
func postsWithAnyTagType(ctx context.Context) ([]Post, error) {
	query, err := tags.From(ctx).Filter(ctx, model.Query[Post](), "posts.id", "post",
		tags.Names("tag 1", "tag 2"), tags.Selection{AnyType: true}, tags.Any)
	if err != nil {
		return nil, err
	}
	return query.Get(ctx)
}
```

### With all tags of any type

Combine `AnyType` with `All` to require all matching tags across types:

```go
func postsWithAllTagTypes(ctx context.Context) ([]Post, error) {
	query, err := tags.From(ctx).Filter(ctx, model.Query[Post](), "posts.id", "post",
		tags.Names("tag 1", "tag 2"), tags.Selection{AnyType: true}, tags.All)
	if err != nil {
		return nil, err
	}
	return query.Get(ctx)
}
```
