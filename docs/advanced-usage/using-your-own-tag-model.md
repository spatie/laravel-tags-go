---
title: Using your own tag model
weight: 4
---

You might want to override tag functionality or add extra fields and methods. Use your own native Laravel model through a typed adapter:

```go
type CustomTag struct {
    tags.Tag
    Color string `json:"color"`
}

func (CustomTag) TableName() string { return "custom_tags" }

func (tag *CustomTag) Creating(ctx context.Context) error {
    tag.Color = "green"
    return nil
}
```

Register it instead of the default tag model:

```go
tags.NewFor(tags.Adapter[CustomTag]{
    Table: "custom_tags",
    Key: "id",
    New: func(tag tags.Tag) CustomTag {
        return CustomTag{Tag: tag}
    },
    Fields: func(tag *CustomTag) *tags.Tag {
        return &tag.Tag
    },
})
```

Get the manager with `tags.FromFor[CustomTag](ctx)`. Creation, saving, lookup, assignment reads, query filters and deletion all use the chosen model. Returned results contain the complete `CustomTag`, including additional fields. Native `Creating`, `Updating` and `Deleting` hooks run as usual.

Keep `Adapter.Table` consistent with the native model's `TableName`, and `Adapter.Key` with the model's primary-key column. Names, slugs, types and ordering retain the standard column names. The adapter's `Fields` must expose the actual tag data, not a detached copy.

The default migrations create the standard tag columns with the configured numeric primary key. Add a migration for extra fields. For a pre-existing schema, set `Config.Migrate` to false and register your own migrations. Do not modify migrations already run in shared environments.

## Custom pivot behavior

PHP's configurable pivot class maps to `Config.Pivots`, which accepts a `PivotStore`. Its `Query` method selects assignments for one owner. `Owners` selects owner keys of the given morph type assigned to any supplied tag ID. `Insert` and `Delete` implement writes and must use the supplied context so rollback works.

`Delete` with nil IDs means detach everything. An empty non-nil slice means detach nothing. Reads, checks, filters, sync and cleanup all use this store. For the default SQL layout, reuse or embed `tags.SQLPivots{Table: "taggables", MorphName: "taggable"}` and override the operations your application needs.

Change `Config.Table` and `Config.MorphName` to customize the assignment table and owner-column prefix without replacing its behavior. When your pivot needs a different schema, disable the default migrations and register your own. Tag deletion uses a cascading foreign key in the standard schema. Custom stores must provide their own tag-deletion cleanup when they do not use that constraint.
