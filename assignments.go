package tags

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

// Owner identifies a saved model by its polymorphic alias and numeric key.
type Owner struct {
	Type string
	ID   int64
}

// PivotStore replaces PHP's custom pivot model. Every assignment read, write,
// cleanup and query filter uses it. Query must select rows for exactly this owner.
// Delete with nil IDs removes all assignments, an empty non-nil slice removes none.
type PivotStore interface {
	Query(Owner) *db.Query
	Owners(morph string, tagIDs []int64) *db.Query
	Insert(context.Context, Owner, []int64) error
	Delete(context.Context, Owner, []int64) error
}

// SQLPivots stores assignments using the standard polymorphic table layout.
type SQLPivots struct{ Table, MorphName string }

func (p SQLPivots) Query(owner Owner) *db.Query {
	return db.Table(p.Table).WhereEq(p.MorphName+"_type", owner.Type).WhereEq(p.MorphName+"_id", owner.ID)
}

// Owners selects owner keys assigned to any of the IDs in the given morph type.
func (p SQLPivots) Owners(morph string, ids []int64) *db.Query {
	return db.Table(p.Table).WhereEq(p.MorphName+"_type", morph).WhereIn("tag_id", ids).Select(p.MorphName + "_id")
}
func (p SQLPivots) Insert(ctx context.Context, owner Owner, ids []int64) error {
	for _, id := range ids {
		_, err := db.Table(p.Table).InsertOrIgnore(ctx, db.Values{"tag_id": id, p.MorphName + "_type": owner.Type, p.MorphName + "_id": owner.ID})
		if err != nil {
			return err
		}
	}
	return nil
}
func (p SQLPivots) Delete(ctx context.Context, owner Owner, ids []int64) error {
	q := p.Query(owner)
	if ids != nil {
		q = q.WhereIn("tag_id", ids)
	}
	_, err := q.Delete(ctx)
	return err
}

// Migrations returns the selected schema's forward-only migrations. Disable
// Config.Migrate and register your own migrations when adding custom model fields.
func (m *Manager[T]) Migrations() []db.Migration {
	return []db.Migration{{Name: "2026_12_02_000001_create_" + m.adapter.Table, Run: func(ctx context.Context) error {
		return schema.Create(ctx, m.adapter.Table, func(t *schema.Blueprint) {
			t.BigIncrements(m.adapter.Key)
			t.JSON("name")
			t.JSON("slug")
			t.String("type").Nullable()
			t.BigInteger("order_column").Nullable()
			t.Timestamps()
		})
	}}, {Name: "2026_12_02_000002_create_" + m.config.Table, Run: func(ctx context.Context) error {
		return schema.Create(ctx, m.config.Table, func(t *schema.Blueprint) {
			t.ForeignID("tag_id").References(m.adapter.Table, m.adapter.Key).CascadeOnDelete()
			t.Morphs(m.config.MorphName)
			t.Unique("tag_id", m.config.MorphName+"_id", m.config.MorphName+"_type")
		})
	}}}
}

// Tags returns attached tags in display order, optionally restricted to one namespace.
func (m *Manager[T]) Tags(owner Owner, s Selection) *model.Builder[T] {
	return m.Query(s).WhereIn(m.adapter.Key, m.config.Pivots.Query(owner).Select("tag_id"))
}

// TranslatedTag retains the complete model beside exact-locale display values.
// Missing translations are nil, without fallback.
type TranslatedTag[T any] struct {
	Tag            T       `json:"tag"`
	NameTranslated *string `json:"name_translated"`
	SlugTranslated *string `json:"slug_translated"`
}

// Translated loads attached tags with localized name and slug values.
func (m *Manager[T]) Translated(ctx context.Context, owner Owner, s Selection) ([]TranslatedTag[T], error) {
	locale := m.locale(s)
	if !validLocale(locale) {
		return nil, ErrInvalidLocale
	}
	attached, err := m.Tags(owner, s).Get(ctx)
	if err != nil {
		return nil, err
	}
	translated := make([]TranslatedTag[T], len(attached))
	for i := range attached {
		fields := m.adapter.Fields(&attached[i])
		translated[i].Tag = attached[i]
		if name, ok := fields.Name.V[locale]; ok {
			translated[i].NameTranslated = &name
		}
		if slug, ok := fields.Slug.V[locale]; ok {
			translated[i].SlugTranslated = &slug
		}
	}
	return translated, nil
}

// Attach resolves names or IDs and attaches each tag at most once.
func (m *Manager[T]) Attach(ctx context.Context, owner Owner, refs []Ref, s Selection) error {
	return m.write(ctx, owner, refs, s, false, false)
}

// Sync replaces all assignments, including other namespaces. Empty input clears them.
func (m *Manager[T]) Sync(ctx context.Context, owner Owner, refs []Ref, s Selection) error {
	return m.write(ctx, owner, refs, s, true, false)
}

// SyncWithType replaces only the exact namespace, preserving every other namespace.
func (m *Manager[T]) SyncWithType(ctx context.Context, owner Owner, refs []Ref, s Selection) error {
	s.AnyType = false
	return m.write(ctx, owner, refs, s, true, true)
}

func (m *Manager[T]) write(ctx context.Context, owner Owner, refs []Ref, s Selection, sync, scoped bool) error {
	if owner.ID == 0 || owner.Type == "" {
		return errors.New("tags: assignments require a saved owner and morph alias")
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		resolved, _, err := m.resolve(ctx, refs, s, true)
		if err != nil {
			return err
		}
		ids := m.tagIDs(resolved)
		if scoped {
			for i := range resolved {
				if !sameType(m.adapter.Fields(&resolved[i]).Type, s.Type) {
					return ErrTypeMismatch
				}
			}
		}
		if sync {
			selection := Selection{AnyType: !scoped, Type: s.Type}
			obsolete, err := m.Tags(owner, selection).WhereNotIn(m.adapter.Key, ids).Get(ctx)
			if err != nil {
				return err
			}
			if err := m.config.Pivots.Delete(ctx, owner, m.tagIDs(obsolete)); err != nil {
				return err
			}
		}
		return m.config.Pivots.Insert(ctx, owner, ids)
	})
}

// Detach removes existing assignments without creating or deleting tag rows.
func (m *Manager[T]) Detach(ctx context.Context, owner Owner, refs []Ref, s Selection) error {
	resolved, _, err := m.resolve(ctx, refs, s, false)
	if err != nil {
		return err
	}
	return m.config.Pivots.Delete(ctx, owner, m.tagIDs(resolved))
}

// DetachAll removes all assignments. Call it in your owner's Deleting hook.
func (m *Manager[T]) DetachAll(ctx context.Context, owner Owner) error {
	return m.config.Pivots.Delete(ctx, owner, nil)
}

// HasTag checks a saved ID or localized name/slug without loading all assignments.
func (m *Manager[T]) HasTag(ctx context.Context, owner Owner, ref Ref, s Selection) (bool, error) {
	resolved, _, err := m.resolve(ctx, []Ref{ref}, s, false)
	if err != nil {
		return false, err
	}
	return m.config.Pivots.Query(owner).WhereIn("tag_id", m.tagIDs(resolved)).Exists(ctx)
}

func (m *Manager[T]) tagIDs(tags []T) []int64 {
	ids := make([]int64, len(tags))
	for i := range tags {
		ids[i] = m.adapter.Fields(&tags[i]).ID
	}
	return ids
}

// Filter applies tag predicates to a native owner query. Key is the qualified
// owner key, such as posts.id. Mode is Any, All or Without.
func (m *Manager[T]) Filter[M any](ctx context.Context, q *model.Builder[M], key, morph string, refs []Ref, s Selection, mode Match) (*model.Builder[M], error) {
	resolved, missing, err := m.resolve(ctx, refs, s, false)
	if err != nil {
		return nil, err
	}
	ids := m.tagIDs(resolved)
	switch mode {
	case Any:
		return q.WhereIn(key, m.config.Pivots.Owners(morph, ids)), nil
	case All:
		if missing {
			return q.WhereRaw("1 = 0"), nil
		}
		for _, id := range ids {
			q = q.WhereIn(key, m.config.Pivots.Owners(morph, []int64{id}))
		}
		return q, nil
	case Without:
		return q.WhereNotIn(key, m.config.Pivots.Owners(morph, ids)), nil
	default:
		return nil, errors.New("tags: invalid match mode")
	}
}

// FilterTypes keeps owners with at least one tag in one of the given namespaces.
func (m *Manager[T]) FilterTypes[M any](ctx context.Context, q *model.Builder[M], key, morph string, types []string) (*model.Builder[M], error) {
	ids, err := db.Table(m.adapter.Table).WhereIn("type", types).Pluck[int64](ctx, m.adapter.Key)
	if err != nil {
		return nil, err
	}
	return q.WhereIn(key, m.config.Pivots.Owners(morph, ids)), nil
}

// Match is a predicate on a model's assigned tags.
type Match int

const (
	Any Match = iota
	All
	Without
)
