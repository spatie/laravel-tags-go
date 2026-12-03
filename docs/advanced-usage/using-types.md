---
title: Using types
weight: 2
---

In your application you might want multiple collections of tags. For example, one group for your News model and another for your BlogPost model. To create separate collections, use tag types.

```go
news := "newsTag"
selection := tags.Selection{Type: &news}
found, err := manager.FindOrCreate(ctx, tags.Names("headline"), selection)
```

`Type: nil` is an exact untyped namespace, distinct from an empty string type. `AnyType: true` removes the namespace restriction and takes precedence over `Type` for lookups.

In addition to names, assignment methods accept saved IDs:

```go
err := manager.Attach(ctx, owner, []tags.Ref{{ID: found[0].ID}}, tags.Selection{})
```

A saved ID preserves its type when no type is specified. Passing an explicit non-nil type rejects IDs of another type.

In addition to `Sync`, `SyncWithType` syncs tags on a per-type basis:

```go
first, second := "firstType", "secondType"
err := manager.SyncWithType(ctx, owner, tags.Names("tagA", "tagB"), tags.Selection{Type: &first})
if err != nil {
    return err
}
err = manager.SyncWithType(ctx, owner, tags.Names("tagC", "tagD"), tags.Selection{Type: &second})
```

This preserves other types. `SyncWithType` with `Type: nil` replaces only untyped assignments. Every supplied ID must belong to that exact namespace, including when the requested namespace is nil.

Get all tags of a specific type with `manager.Query(selection).Get(ctx)`. Get only those attached to an owner with `manager.Tags(owner, selection).Get(ctx)`. To retrieve every attached type, pass `Selection{AnyType: true}`.
