// Package tags stores translated tags and assigns them to Laravel Go models.
package tags

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/spatie/laravel-translatable-go"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
)

var (
	ErrInvalidNames  = errors.New("tags: names must contain nonblank translations")
	ErrInvalidLocale = errors.New("tags: invalid locale")
	ErrTypeMismatch  = errors.New("tags: tag belongs to another type")
	ErrInvalidOrder  = errors.New("tags: invalid order")
)

// Tag is the default model. Type nil is distinct from an empty string type.
type Tag struct {
	ID          int64                      `json:"id"`
	Name        db.JSON[map[string]string] `json:"name"`
	Slug        db.JSON[map[string]string] `json:"slug"`
	Type        *string                    `json:"type"`
	OrderColumn *int64                     `json:"order_column"`
	CreatedAt   *time.Time                 `json:"created_at"`
	UpdatedAt   *time.Time                 `json:"updated_at"`
}

// TableName keeps the standard table when Tag is embedded in custom models.
func (Tag) TableName() string { return "tags" }

func (*Tag) TranslatableAttributes() []string { return []string{"name", "slug"} }

// TranslationAttribute adapts the string-only tag columns to Translatable's JSON model.
func (t *Tag) TranslationAttribute(column string) (any, error) {
	var values map[string]string
	switch column {
	case "name":
		values = t.Name.V
	case "slug":
		values = t.Slug.V
	default:
		return nil, fmt.Errorf("%w: %s", translatable.ErrNotTranslatable, column)
	}
	if values == nil {
		return nil, nil
	}
	object := make(map[string]any, len(values))
	for locale, value := range values {
		object[locale] = value
	}
	return object, nil
}

// SetTranslationAttribute accepts JSON objects of strings or null, never nested values.
func (t *Tag) SetTranslationAttribute(column string, value any) error {
	if column != "name" && column != "slug" {
		return fmt.Errorf("%w: %s", translatable.ErrNotTranslatable, column)
	}
	var values map[string]string
	if value != nil {
		object, ok := value.(map[string]any)
		if !ok {
			return translatable.ErrInvalidTranslations
		}
		values = make(map[string]string, len(object))
		for locale, raw := range object {
			text, ok := raw.(string)
			if !ok {
				return ErrInvalidNames
			}
			values[locale] = text
		}
	}
	if column == "name" {
		t.Name.V = values
	} else {
		t.Slug.V = values
	}
	return nil
}

// Adapter selects a native model, its table and numeric primary key. New may
// supply additional required fields. Fields exposes its tag columns.
// Name, slug, type and order_column retain their standard database names.
type Adapter[T any] struct {
	Table  string
	Key    string
	New    func(Tag) T
	Fields func(*T) *Tag
}

// Config contains application-scoped defaults. Callbacks run after environment settings.
type Config struct {
	Locale       string
	Table        string
	MorphName    string
	Slugger      func(name, locale string) string
	Pivots       PivotStore
	Migrate      bool
	Translations translatable.Config
}

// Selection controls exact namespace and locale matching. AnyType removes the
// namespace restriction. An empty Locale uses the configured default.
type Selection struct {
	Type    *string
	Locale  string
	AnyType bool
}

// Ref selects a saved tag by ID or a name/slug when ID is zero.
type Ref struct {
	ID   int64
	Name string
}

// Names converts names and slugs to references, preserving their order.
func Names(names ...string) []Ref {
	refs := make([]Ref, len(names))
	for i, name := range names {
		refs[i].Name = name
	}
	return refs
}

// Package installs a Manager for the chosen model type.
type Package[T any] struct {
	adapter   Adapter[T]
	configure []func(*Config)
}

// New installs the default Tag model.
func New(configure ...func(*Config)) *Package[Tag] {
	return NewFor(Adapter[Tag]{Table: "tags", Key: "id", New: func(t Tag) Tag { return t }, Fields: func(t *Tag) *Tag { return t }}, configure...)
}

// NewFor installs an application's custom tag model and pivot implementation.
func NewFor[T any](adapter Adapter[T], configure ...func(*Config)) *Package[T] {
	return &Package[T]{adapter: adapter, configure: configure}
}

// Register builds fresh state and registers forward-only migrations without running them.
func (p *Package[T]) Register(app *laravel.Registrar) error {
	cfg := Config{
		Locale:       app.Env().String("TAGS_LOCALE", "en"),
		Table:        app.Env().String("TAGS_TABLE", "taggables"),
		MorphName:    app.Env().String("TAGS_MORPH_NAME", "taggable"),
		Migrate:      true,
		Slugger:      func(name, _ string) string { return str.Slug(str.ASCII(strings.ReplaceAll(name, "@", " at "))) },
		Translations: translatable.DefaultConfig(),
	}
	for _, change := range p.configure {
		change(&cfg)
	}
	if !validIdentifier(cfg.Table) || !validIdentifier(cfg.MorphName) || !validIdentifier(p.adapter.Table) || !validIdentifier(p.adapter.Key) {
		return errors.New("tags: table, key and morph names must be SQL identifiers")
	}
	if !validLocale(cfg.Locale) {
		return ErrInvalidLocale
	}
	if cfg.Slugger == nil || p.adapter.New == nil || p.adapter.Fields == nil {
		return errors.New("tags: slugger and model adapter are required")
	}
	if cfg.Pivots == nil {
		cfg.Pivots = SQLPivots{Table: cfg.Table, MorphName: cfg.MorphName}
	}
	service := &Manager[T]{config: cfg, adapter: p.adapter}
	app.Services(service)
	if cfg.Migrate {
		app.Migrations(service.Migrations()...)
	}
	return nil
}

// Manager performs all operations with the selected native model.
type Manager[T any] struct {
	config  Config
	adapter Adapter[T]
}

// From returns the default model's manager in the current application.
func From(ctx context.Context) *Manager[Tag] { return FromFor[Tag](ctx) }

// FromFor returns the custom model's manager in the current application.
func FromFor[T any](ctx context.Context) *Manager[T] { return laravel.ServicesOf[*Manager[T]](ctx) }

// Locale returns the configured default tag locale.
func (m *Manager[T]) Locale() string { return m.config.Locale }

// Translations returns a view over the complete custom model when it implements
// translatable.Model, or its adapter's tag fields otherwise. Setters do not persist.
func (m *Manager[T]) Translations(tag *T) *translatable.Translations {
	translationModel, ok := any(tag).(translatable.Model)
	if !ok {
		translationModel = m.adapter.Fields(tag)
	}
	cfg := m.config.Translations
	cfg.Locale = m.config.Locale
	return translatable.For(translationModel, cfg)
}

func (m *Manager[T]) locale(s Selection) string {
	if s.Locale != "" {
		return s.Locale
	}
	return m.config.Locale
}

// Query returns a composable query in display order with a deterministic key tie-breaker.
func (m *Manager[T]) Query(s Selection) *model.Builder[T] {
	q := model.Query[T]().OrderBy("order_column").OrderBy(m.adapter.Key)
	if !s.AnyType {
		q = q.WhereNotDistinctFrom("type", s.Type)
	}
	return q
}

// Matching finds a translated name or slug. Matching never uses translation fallback.
func (m *Manager[T]) Matching(names []string, s Selection) *model.Builder[T] {
	locale := m.locale(s)
	return m.Query(s).WhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
		return q.WhereIn("name->"+locale, names).OrWhereGroup(func(q *model.Builder[T]) *model.Builder[T] { return q.WhereIn("slug->"+locale, names) })
	})
}

// Find reads one tag, returning the framework's NotFoundError when absent.
func (m *Manager[T]) Find(ctx context.Context, name string, s Selection) (T, error) {
	if !validLocale(m.locale(s)) {
		var zero T
		return zero, ErrInvalidLocale
	}
	return m.Matching([]string{name}, s).First(ctx)
}

// Containing searches localized names case-insensitively. % and _ are SQL wildcards.
func (m *Manager[T]) Containing(search string, s Selection) *model.Builder[T] {
	return m.Query(s).WhereLike("name->"+m.locale(s), "%"+search+"%", false)
}

// FindOrCreate resolves one batch lookup, reuses duplicates, and preserves input order.
// There is no cross-process uniqueness guarantee for arbitrary translated JSON maps.
func (m *Manager[T]) FindOrCreate(ctx context.Context, refs []Ref, s Selection) ([]T, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) ([]T, error) {
		resolved, _, err := m.resolve(ctx, refs, s, true)
		return resolved, err
	})
}

func (m *Manager[T]) resolve(ctx context.Context, refs []Ref, s Selection, create bool) ([]T, bool, error) {
	locale := m.locale(s)
	if !validLocale(locale) {
		return nil, false, ErrInvalidLocale
	}
	names := make([]string, 0, len(refs))
	ids := make([]int64, 0, len(refs))
	for _, ref := range refs {
		if ref.ID != 0 {
			ids = append(ids, ref.ID)
		} else {
			names = append(names, ref.Name)
		}
	}
	existing, err := model.Query[T]().WhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
		return q.WhereIn(m.adapter.Key, ids).OrWhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
			q = q.WhereGroup(func(q *model.Builder[T]) *model.Builder[T] {
				return q.WhereIn("name->"+locale, names).OrWhereGroup(func(q *model.Builder[T]) *model.Builder[T] { return q.WhereIn("slug->"+locale, names) })
			})
			if !s.AnyType {
				q = q.WhereNotDistinctFrom("type", s.Type)
			}
			return q
		})
	}).OrderBy("order_column").OrderBy(m.adapter.Key).Get(ctx)
	if err != nil {
		return nil, false, err
	}
	resolved := make([]T, 0, len(refs))
	missing := false
	for _, ref := range refs {
		found := false
		for i := range existing {
			fields := m.adapter.Fields(&existing[i])
			if ref.ID == 0 && !s.AnyType && !sameType(fields.Type, s.Type) {
				continue
			}
			name, hasName := fields.Name.V[locale]
			slug, hasSlug := fields.Slug.V[locale]
			if ref.ID != 0 && fields.ID == ref.ID || ref.ID == 0 && (hasName && name == ref.Name || hasSlug && slug == ref.Name) {
				if !s.AnyType && s.Type != nil && !sameType(fields.Type, s.Type) {
					return nil, false, ErrTypeMismatch
				}
				resolved = append(resolved, existing[i])
				found = true
				if ref.ID != 0 || !s.AnyType {
					break
				}
			}
		}
		if found {
			continue
		}
		if ref.ID != 0 {
			return nil, false, &db.NotFoundError{Table: m.adapter.Table}
		}
		if !create {
			missing = true
			continue
		}
		tag, err := m.Create(ctx, map[string]string{locale: ref.Name}, s.Type)
		if err != nil {
			return nil, false, err
		}
		existing = append(existing, tag)
		resolved = append(resolved, tag)
	}
	return resolved, missing, nil
}

// Create inserts a translated tag with generated slugs and the next global order.
func (m *Manager[T]) Create(ctx context.Context, names map[string]string, tagType *string) (T, error) {
	var tag T
	err := db.Transaction(ctx, func(ctx context.Context) error {
		tag = m.adapter.New(Tag{Type: tagType})
		view := m.Translations(&tag)
		for _, locale := range slices.Sorted(maps.Keys(names)) {
			if err := view.SetTranslation(ctx, "name", locale, names[locale]); err != nil {
				return err
			}
		}
		if err := m.prepare(ctx, &tag); err != nil {
			return err
		}
		maximum, err := db.Table(m.adapter.Table).Max[*int64](ctx, "order_column")
		if err != nil {
			return err
		}
		order := int64(1)
		if maximum != nil {
			if *maximum == math.MaxInt64 {
				return ErrInvalidOrder
			}
			order = *maximum + 1
		}
		m.adapter.Fields(&tag).OrderColumn = &order
		return model.Create(ctx, &tag)
	})
	return tag, err
}

// Save regenerates every localized slug before saving the complete custom model.
func (m *Manager[T]) Save(ctx context.Context, tag *T) error {
	if err := m.prepare(ctx, tag); err != nil {
		return err
	}
	return model.Save(ctx, tag)
}

func (m *Manager[T]) prepare(ctx context.Context, tag *T) error {
	fields := m.adapter.Fields(tag)
	if len(fields.Name.V) == 0 {
		return ErrInvalidNames
	}
	for locale, name := range fields.Name.V {
		if !validLocale(locale) {
			return ErrInvalidLocale
		}
		if strings.TrimSpace(name) == "" {
			return ErrInvalidNames
		}
	}
	fields.Slug.V = make(map[string]string, len(fields.Name.V))
	view := m.Translations(tag)
	for _, locale := range slices.Sorted(maps.Keys(fields.Name.V)) {
		if err := view.SetTranslation(ctx, "slug", locale, m.config.Slugger(fields.Name.V[locale], locale)); err != nil {
			return err
		}
	}
	return nil
}

// Delete removes a tag and its assignments through the native model's hooks.
func (m *Manager[T]) Delete(ctx context.Context, tag *T) error { return model.Delete(ctx, tag) }

// Types returns distinct namespaces alphabetically, including the nil namespace.
func (m *Manager[T]) Types(ctx context.Context) ([]*string, error) {
	return db.Table(m.adapter.Table).Distinct().OrderBy("type").Pluck[*string](ctx, "type")
}

func sameType(a, b *string) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
func validLocale(s string) bool {
	return s != "" && strings.IndexFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}) == -1
}
func validIdentifier(s string) bool {
	return validLocale(s) && !strings.Contains(s, "-") && !(s[0] >= '0' && s[0] <= '9')
}

// SetOrder assigns positions starting at one. Unlisted tags keep their positions.
// Missing or duplicate IDs reject the entire transaction.
func (m *Manager[T]) SetOrder(ctx context.Context, ids []int64) error {
	unique := slices.Clone(ids)
	slices.Sort(unique)
	if len(slices.Compact(unique)) != len(ids) {
		return ErrInvalidOrder
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		count, err := db.Table(m.adapter.Table).WhereIn(m.adapter.Key, ids).Count(ctx)
		if err != nil {
			return err
		}
		if count != len(ids) {
			return &db.NotFoundError{}
		}
		for i, id := range ids {
			if _, err := db.Table(m.adapter.Table).WhereEq(m.adapter.Key, id).Update(ctx, db.Values{"order_column": i + 1}); err != nil {
				return err
			}
		}
		return nil
	})
}

// Move repositions a tag by offset, clamped at either end. Use a sufficiently
// large positive or negative offset to move to the end or start.
func (m *Manager[T]) Move(ctx context.Context, id int64, offset int) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		ids, err := db.Table(m.adapter.Table).OrderBy("order_column").OrderBy(m.adapter.Key).Pluck[int64](ctx, m.adapter.Key)
		if err != nil {
			return err
		}
		from := slices.Index(ids, id)
		if from < 0 {
			return &db.NotFoundError{}
		}
		to := from
		if offset > 0 {
			to += min(offset, len(ids)-1-from)
		} else {
			to += max(offset, -from)
		}
		ids = slices.Delete(ids, from, from+1)
		ids = slices.Insert(ids, to, id)
		return m.SetOrder(ctx, ids)
	})
}

// SwapOrder exchanges two saved tags' order values atomically.
func (m *Manager[T]) SwapOrder(ctx context.Context, first, second int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		a, err := db.Table(m.adapter.Table).WhereEq(m.adapter.Key, first).Value[*int64](ctx, "order_column")
		if err != nil {
			return err
		}
		b, err := db.Table(m.adapter.Table).WhereEq(m.adapter.Key, second).Value[*int64](ctx, "order_column")
		if err != nil {
			return err
		}
		if _, err := db.Table(m.adapter.Table).WhereEq(m.adapter.Key, first).Update(ctx, db.Values{"order_column": b}); err != nil {
			return err
		}
		_, err = db.Table(m.adapter.Table).WhereEq(m.adapter.Key, second).Update(ctx, db.Values{"order_column": a})
		return err
	})
}

var _ laravel.Package = (*Package[Tag])(nil)
var _ translatable.Model = (*Tag)(nil)
