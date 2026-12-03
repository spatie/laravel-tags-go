---
title: Sorting tags
weight: 3
---

Whenever a tag is created through the manager, its `order_column` is set to the highest value in that column plus one. Ordering is global, not per type. The manager assigns this value after calling your custom model constructor. To change it afterward, update `OrderColumn` and call `Save` or use the ordering methods below.

```go
ordered, err := manager.Query(tags.Selection{AnyType: true}).Get(ctx)
```

Queries sort on `order_column`, then the primary key to break ties. Imported NULL order values remain readable. Their position follows the database's NULL ordering.

You can set a new order entirely:

```go
err := manager.SetOrder(ctx, []int64{third.ID, first.ID, second.ID})
```

Positions start at one. Unlisted tags keep their existing values. Duplicate or missing IDs reject the whole operation.

Move tags up, down, to the start or to the end:

```go
func moveUp(ctx context.Context, tag tags.Tag) error {
    return tags.From(ctx).Move(ctx, tag.ID, -1)
}
```

Import `context` and `github.com/spatie/laravel-tags-go`. Pass `1` to move down, `-len(ordered)` to move to the start, or `len(ordered)` to move to the end. `manager.SwapOrder(ctx, first.ID, second.ID)` swaps two tags. Return the error from each operation.

Moves clamp at the first or last position and normalize the ordered list to consecutive positions. Each operation is transactional. Coordinate concurrent reorder requests in your application if their relative order matters.

You can also manually change `tag.OrderColumn` and call `manager.Save(ctx, &tag)`.
