package tags_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/spatie/laravel-tags-go"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"
)

type CustomTag struct {
	tags.Tag
	Color string `json:"color"`
}

func (CustomTag) TableName() string                 { return "custom_tags" }
func (t *CustomTag) Creating(context.Context) error { t.Color = "green"; return nil }
func (t *CustomTag) Updating(_ context.Context, values db.Values) error {
	values["color"] = "blue"
	return nil
}

func (*CustomTag) MutateTranslation(_ context.Context, key, locale string, value any) (any, error) {
	if key == "name" && value == "Rejected" {
		return nil, tags.ErrInvalidNames
	}
	if key == "slug" {
		return "custom-" + value.(string), nil
	}
	return value, nil
}

type customPivots struct{ tags.SQLPivots }

func (p customPivots) Query(owner tags.Owner) *db.Query {
	return p.SQLPivots.Query(owner).WhereEq("source", "custom")
}
func (p customPivots) Owners(morph string, ids []int64) *db.Query {
	return p.SQLPivots.Owners(morph, ids).WhereEq("source", "custom")
}
func (p customPivots) Insert(ctx context.Context, owner tags.Owner, ids []int64) error {
	for _, id := range ids {
		_, err := db.Table(p.Table).InsertOrIgnore(ctx, db.Values{"tag_id": id, "owner_type": owner.Type, "owner_id": owner.ID, "source": "custom"})
		if err != nil {
			return err
		}
	}
	return nil
}
func (p customPivots) Delete(ctx context.Context, owner tags.Owner, ids []int64) error {
	q := p.Query(owner)
	if ids != nil {
		q = q.WhereIn("tag_id", ids)
	}
	_, err := q.Delete(ctx)
	return err
}

func TestCustomModelAndPivotAreUsedAcrossEveryOperation(t *testing.T) {
	pkg := tags.NewFor(tags.Adapter[CustomTag]{
		Table: "custom_tags", Key: "id",
		New:    func(tag tags.Tag) CustomTag { return CustomTag{Tag: tag, Color: "red"} },
		Fields: func(tag *CustomTag) *tags.Tag { return &tag.Tag },
	}, func(c *tags.Config) {
		c.Locale = "nl"
		c.Table = "assignments"
		c.MorphName = "owner"
		c.Slugger = func(name, locale string) string { return locale + "-" + strings.ToUpper(name) }
		c.Pivots = customPivots{tags.SQLPivots{Table: c.Table, MorphName: c.MorphName}}
	})
	client := newApp(t, pkg, db.Migration{Name: "2026_12_03_custom_fields", Run: func(ctx context.Context) error {
		if err := schema.Alter(ctx, "custom_tags", func(t *schema.Blueprint) { t.String("color") }); err != nil {
			return err
		}
		return schema.Alter(ctx, "assignments", func(t *schema.Blueprint) { t.String("source").Default("manual") })
	}})
	ctx := client.Context()
	m := tags.FromFor[CustomTag](ctx)
	post := Post{Title: "custom"}
	must(t, model.Create(ctx, &post))
	owner := tags.Owner{Type: "posts", ID: post.ID}
	must(t, m.Attach(ctx, owner, tags.Names("Label"), tags.Selection{}))
	tag, err := m.Find(ctx, "custom-nl-LABEL", tags.Selection{})
	must(t, err)
	if tag.Color != "green" || tag.Name.V["nl"] != "Label" {
		t.Fatalf("custom create/query not used: %+v", tag)
	}
	tag.Name.V["nl"] = "Nieuw"
	must(t, m.Save(ctx, &tag))
	loaded, err := m.Tags(owner, tags.Selection{}).First(ctx)
	must(t, err)
	if loaded.Color != "blue" || loaded.Slug.V["nl"] != "custom-nl-NIEUW" {
		t.Fatalf("custom save/assignment not used: %+v", loaded)
	}
	q, err := m.Filter(ctx, model.Query[Post](), "posts.id", "posts", tags.Names("Nieuw"), tags.Selection{}, tags.All)
	must(t, err)
	count, err := q.Count(ctx)
	must(t, err)
	if count != 1 {
		t.Fatal("custom pivot filter not used")
	}
	err = m.Attach(ctx, owner, tags.Names("Should roll back", "Rejected"), tags.Selection{})
	if !errors.Is(err, tags.ErrInvalidNames) {
		t.Fatalf("custom translation mutator failure: %v", err)
	}
	_, err = m.Find(ctx, "Should roll back", tags.Selection{})
	if !db.IsNotFound(err) {
		t.Fatalf("mutator failure did not roll back new tags: %v", err)
	}
	manual := tags.Owner{Type: "posts", ID: post.ID + 1}
	must(t, db.Table("assignments").Insert(ctx, db.Values{"tag_id": tag.ID, "owner_type": manual.Type, "owner_id": manual.ID, "source": "manual"}))
	has, err := m.HasTag(ctx, manual, tags.Ref{ID: tag.ID}, tags.Selection{})
	must(t, err)
	if has {
		t.Fatal("custom read policy ignored")
	}
	must(t, m.DetachAll(ctx, manual))
	client.AssertDatabaseHas("assignments", db.Values{"owner_id": manual.ID})
	must(t, m.Sync(ctx, owner, tags.Names("Other"), tags.Selection{}))
	must(t, m.Detach(ctx, owner, tags.Names("Other"), tags.Selection{}))
	client.AssertDatabaseCount("assignments", 1)
	must(t, m.Delete(ctx, &tag))
	client.AssertDatabaseCount("assignments", 0)
}

var errPivot = errors.New("custom pivot rejected write")

type rejectedPivots struct{ tags.SQLPivots }

func (p rejectedPivots) Insert(ctx context.Context, owner tags.Owner, ids []int64) error {
	if err := p.SQLPivots.Insert(ctx, owner, ids); err != nil {
		return err
	}
	return errPivot
}

func TestPivotFailureRollsBackNewTagsAndAssignments(t *testing.T) {
	client := newApp(t, tags.New(func(c *tags.Config) {
		c.Pivots = rejectedPivots{tags.SQLPivots{Table: c.Table, MorphName: c.MorphName}}
	}))
	ctx := client.Context()
	err := tags.From(ctx).Attach(ctx, tags.Owner{Type: "posts", ID: 12}, tags.Names("Uncommitted"), tags.Selection{})
	if !errors.Is(err, errPivot) {
		t.Fatalf("failure not returned: %v", err)
	}
	client.AssertDatabaseCount("tags", 0)
	client.AssertDatabaseCount("taggables", 0)
}

type RenamedKeyTag struct {
	ID          int64                      `json:"id" db:"tag_key"`
	Name        db.JSON[map[string]string] `json:"name"`
	Slug        db.JSON[map[string]string] `json:"slug"`
	Type        *string                    `json:"type"`
	OrderColumn *int64                     `json:"order_column"`
	CreatedAt   *time.Time                 `json:"created_at"`
	UpdatedAt   *time.Time                 `json:"updated_at"`
}

func (RenamedKeyTag) TableName() string { return "renamed_tags" }

func TestCustomNumericKeyIsUsedForMigrationsAndAssignments(t *testing.T) {
	client := newApp(t, tags.NewFor(tags.Adapter[RenamedKeyTag]{
		Table: "renamed_tags", Key: "tag_key",
		New:    func(tag tags.Tag) RenamedKeyTag { return RenamedKeyTag(tag) },
		Fields: func(tag *RenamedKeyTag) *tags.Tag { return (*tags.Tag)(tag) },
	}))
	ctx := client.Context()
	m := tags.FromFor[RenamedKeyTag](ctx)
	owner := tags.Owner{Type: "posts", ID: 19}
	must(t, m.Attach(ctx, owner, tags.Names("Renamed key"), tags.Selection{}))
	tag, err := m.Find(ctx, "renamed-key", tags.Selection{})
	must(t, err)
	if tag.ID == 0 {
		t.Fatal("custom key was not populated")
	}
	attached, err := m.Tags(owner, tags.Selection{}).Get(ctx)
	must(t, err)
	if len(attached) != 1 || attached[0].ID != tag.ID {
		t.Fatalf("custom key assignment: %+v", attached)
	}
	tag.Name.V["en"] = "Changed"
	must(t, m.Save(ctx, &tag))
	must(t, m.SetOrder(ctx, []int64{tag.ID}))
	must(t, m.Delete(ctx, &tag))
	client.AssertDatabaseCount("taggables", 0)
}
