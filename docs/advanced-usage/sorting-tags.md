---
title: Sorting tags
weight: 3
---

Whenever a tag is created through the manager, its `order_column` is set to the highest value in that column plus one.

Get all tags sorted on `order_column`:

```go
func orderedTags(ctx context.Context) ([]tags.Tag, error) {
	return tags.From(ctx).Query(tags.Selection{AnyType: true}).Get(ctx)
}
```

You can set a new order entirely:

```go
func reorderTags(ctx context.Context, ids []int64) error {
	return tags.From(ctx).SetOrder(ctx, ids)
}
```

Move a tag up or down with `Move`. A negative distance moves it up, a positive distance moves it down. A distance beyond either end moves it to the start or end:

```go
func moveTagUp(ctx context.Context, tag tags.Tag) error {
	return tags.From(ctx).Move(ctx, tag.ID, -1)
}

func swapTags(ctx context.Context, first, second tags.Tag) error {
	return tags.From(ctx).SwapOrder(ctx, first.ID, second.ID)
}
```

You can also manually change `tag.OrderColumn` and save the tag with the manager.
