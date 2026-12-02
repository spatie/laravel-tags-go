---
title: Retrieving tagged models
weight: 2
---

The package provides `Filter` with `Any`, `All` and `Without` match modes to help you find models with certain tags. It returns a composable native model query and never creates tags.

### With any tags

The `Any` mode returns models that have one or more of the given tags. Set `Selection.Type` to look for a specified type. Without it, only untyped tags match.

```go
query, err := manager.Filter(ctx, model.Query[Post](), "posts.id", "posts",
    tags.Names("tag 1", "tag 2"), tags.Selection{}, tags.Any)
if err != nil {
    return err
}
posts, err := query.OrderBy("id").Get(ctx)
```

`posts.id` is the qualified owner key, and `posts` is the stored morph alias. These must describe the query's model. Use application-defined identifiers, not request input.

### With all tags

The `All` mode returns only models that have all the given tags. A non-existing name or a correct name with the wrong type matches no models.

```go
query, err := manager.Filter(ctx, model.Query[Post](), "posts.id", "posts",
    tags.Names("tag 1", "tag 2"), tags.Selection{}, tags.All)
```

### With any tags of any type

Set `AnyType` to remove namespace restrictions on names and slugs:

```go
query, err := manager.Filter(ctx, model.Query[Post](), "posts.id", "posts",
    tags.Names("tag 1", "tag 2"), tags.Selection{AnyType: true}, tags.Any)
```

### With all tags of any type

Combine `AnyType` with `All` to require every matching tag across types. If the same name identifies tags in two types, both tag IDs must be attached. A missing name matches no models.

```go
query, err := manager.Filter(ctx, model.Query[Post](), "posts.id", "posts",
    tags.Names("tag 1", "tag 2"), tags.Selection{AnyType: true}, tags.All)
```

### Without tags and with tags of a type

Use `Without` to exclude owners with any matching tag. `FilterTypes(ctx, query, "posts.id", "posts", []string{"news", "blog"})` matches at least one tag in any listed type.

An empty `Any` list matches nothing. Empty `All` and `Without` lists leave the owner set unchanged. Unknown names are ignored for `Any` and `Without`. Unknown nonzero IDs return an error.
