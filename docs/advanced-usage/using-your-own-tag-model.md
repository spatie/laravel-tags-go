---
title: Using your own tag model
weight: 4
---

You might want to override tag functionality or add extra fields and methods. Use your own Laravel Go model through a typed adapter:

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

func customTagPackage() *tags.Package[CustomTag] {
	return tags.NewFor(tags.Adapter[CustomTag]{
		Table: "custom_tags",
		Key:   "id",
		New: func(tag tags.Tag) CustomTag {
			return CustomTag{Tag: tag}
		},
		Fields: func(tag *CustomTag) *tags.Tag {
			return &tag.Tag
		},
	})
}
```

Register this package instead of `tags.New()`. Get the manager with `tags.FromFor[CustomTag](ctx)` and bind it to a saved model with `manager.For(post)`. It uses your custom model for creating, saving and retrieving tags.

Keep the adapter's table and key consistent with your model. Add a migration for extra fields. If you declare a tags relationship on the owner, use the custom tag type and table in that declaration too.

For custom pivot behavior, set `Config.Pivots` to a `tags.PivotStore`. Set `Migrate` to false when your custom schema needs its own migrations.
