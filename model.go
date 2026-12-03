package tags

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/model"
)

// Tagged binds tag operations to a saved model's native primary key and morph name.
// Declare a Tags relationship on the model for native eager loading and Related queries.
type Tagged[T any] struct {
	manager *Manager[T]
	owner   Owner
}

// For returns tag operations for a saved model using the application's default tag model.
func For[M any](ctx context.Context, owner *M) (*Tagged[Tag], error) {
	return From(ctx).For(owner)
}

// For binds a custom tag manager to a saved application model. The primary key
// must fit a nonzero int64, matching the taggables schema. Route keys are not used.
func (m *Manager[T]) For[M any](owner *M) (*Tagged[T], error) {
	if owner == nil {
		return nil, fmt.Errorf("tags: a saved model is required")
	}
	id, err := strconv.ParseInt(fmt.Sprint(model.Keys([]M{*owner})[0]), 10, 64)
	if err != nil || id == 0 {
		return nil, fmt.Errorf("tags: model must have a saved numeric primary key")
	}
	return &Tagged[T]{manager: m, owner: Owner{Type: model.MorphName[M](), ID: id}}, nil
}

// Attach resolves names or IDs and attaches tags idempotently to a saved model.
// With no selection it uses untyped tags in the configured locale.
func Attach[M any](ctx context.Context, owner *M, refs []Ref, selection ...Selection) error {
	tagged, err := For(ctx, owner)
	if err != nil {
		return err
	}
	return tagged.Attach(ctx, refs, selection...)
}

// Sync replaces all assignments on a saved model, including other namespaces.
// An empty list clears every assignment. Use For with a custom tag manager.
func Sync[M any](ctx context.Context, owner *M, refs []Ref, selection ...Selection) error {
	tagged, err := For(ctx, owner)
	if err != nil {
		return err
	}
	return tagged.Sync(ctx, refs, selection...)
}

// SyncWithType replaces only the selected namespace on a saved model.
func SyncWithType[M any](ctx context.Context, owner *M, refs []Ref, selection ...Selection) error {
	tagged, err := For(ctx, owner)
	if err != nil {
		return err
	}
	return tagged.SyncWithType(ctx, refs, selection...)
}

// Detach removes assignments from a saved model without deleting tags.
func Detach[M any](ctx context.Context, owner *M, refs []Ref, selection ...Selection) error {
	tagged, err := For(ctx, owner)
	if err != nil {
		return err
	}
	return tagged.Detach(ctx, refs, selection...)
}

// DetachAll removes every assignment from a saved model.
func DetachAll[M any](ctx context.Context, owner *M) error {
	tagged, err := For(ctx, owner)
	if err != nil {
		return err
	}
	return tagged.DetachAll(ctx)
}

// HasTag checks a saved model's assignments without loading its relationship.
func HasTag[M any](ctx context.Context, owner *M, ref Ref, selection ...Selection) (bool, error) {
	tagged, err := For(ctx, owner)
	if err != nil {
		return false, err
	}
	return tagged.HasTag(ctx, ref, selection...)
}

func selectionOrDefault(selections []Selection) Selection {
	if len(selections) > 0 {
		return selections[0]
	}
	return Selection{}
}

// Attach resolves and attaches tags without duplicating existing assignments.
func (t *Tagged[T]) Attach(ctx context.Context, refs []Ref, selection ...Selection) error {
	return t.manager.Attach(ctx, t.owner, refs, selectionOrDefault(selection))
}

// Sync replaces every assignment, including tags in other namespaces.
func (t *Tagged[T]) Sync(ctx context.Context, refs []Ref, selection ...Selection) error {
	return t.manager.Sync(ctx, t.owner, refs, selectionOrDefault(selection))
}

// SyncWithType replaces only the selected namespace.
func (t *Tagged[T]) SyncWithType(ctx context.Context, refs []Ref, selection ...Selection) error {
	return t.manager.SyncWithType(ctx, t.owner, refs, selectionOrDefault(selection))
}

// Detach removes assignments without deleting tags.
func (t *Tagged[T]) Detach(ctx context.Context, refs []Ref, selection ...Selection) error {
	return t.manager.Detach(ctx, t.owner, refs, selectionOrDefault(selection))
}

// DetachAll removes every assignment, including tags in other namespaces.
func (t *Tagged[T]) DetachAll(ctx context.Context) error {
	return t.manager.DetachAll(ctx, t.owner)
}

// HasTag checks one saved tag or localized name without loading the relationship.
func (t *Tagged[T]) HasTag(ctx context.Context, ref Ref, selection ...Selection) (bool, error) {
	return t.manager.HasTag(ctx, t.owner, ref, selectionOrDefault(selection))
}

// Query returns attached tags in display order. The default includes every type,
// matching an unfiltered native Tags relationship. Pass a selection to restrict it.
func (t *Tagged[T]) Query(selection ...Selection) *model.Builder[T] {
	if len(selection) == 0 {
		selection = []Selection{{AnyType: true}}
	}
	return t.manager.Tags(t.owner, selection[0])
}
