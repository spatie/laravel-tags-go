---
title: Adding translations
weight: 1
---

When using the package as described in the basic usage section, all tags are stored in the configured tag locale. If you're creating a multilingual app, you can translate the tags. Here's a quick example:

```go
func translateTag(ctx context.Context) error {
	manager := tags.From(ctx)
	tag, err := manager.Find(ctx, "my tag", tags.Selection{})
	if err != nil {
		return err
	}
	translations := manager.Translations(&tag)
	if err := translations.SetTranslation(ctx, "name", "fr", "mon tag"); err != nil {
		return err
	}
	if err := translations.SetTranslation(ctx, "name", "nl", "mijn tag"); err != nil {
		return err
	}
	return manager.Save(ctx, &tag)
}
```

The translations are stored in the `name` JSON column of the `tags` table. Saving also generates translated slugs. To find a tag with a specific translation, use Laravel's JSON query support:

```go
func frenchTag(ctx context.Context) (tags.Tag, error) {
	return tags.From(ctx).Query(tags.Selection{AnyType: true}).
		WhereEq("name->fr", "mon tag").First(ctx)
}
```

Behind the scenes, [Translatable Go](https://github.com/spatie/laravel-translatable-go) is used. The view returned by `manager.Translations(&tag)` gives you access to its translation methods. Tag names must be strings.
