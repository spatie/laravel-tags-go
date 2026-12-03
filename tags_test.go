package tags_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/spatie/laravel-tags-go"
	"github.com/spatie/laravel-translatable-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/schema"
	"go.laravel.com/web"
)

func ExampleNames() {
	refs := tags.Names("Go", "Web development", "Go")
	refs = append(refs, tags.Ref{ID: 42})
	for _, ref := range refs {
		fmt.Printf("id=%d name=%q\n", ref.ID, ref.Name)
	}
	// Output:
	// id=0 name="Go"
	// id=0 name="Web development"
	// id=0 name="Go"
	// id=42 name=""
}

type Post struct {
	ID    int64      `json:"id"`
	Title string     `json:"title"`
	Tags  []tags.Tag `json:"tags,omitzero" model:"morph_to_many,name=taggable"`
}

func (Post) MorphName() string { return "posts" }

func (p *Post) Deleting(ctx context.Context) error {
	return tags.From(ctx).DetachAll(ctx, tags.Owner{Type: "posts", ID: p.ID})
}

func newApp(t testing.TB, pkg laravel.Package, migrations ...db.Migration) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{pkg},
		Drivers:  []db.Driver{sqlite.Driver},
		Migrations: append([]db.Migration{{Name: "2026_12_01_create_posts", Run: func(ctx context.Context) error {
			return schema.Create(ctx, "posts", func(table *schema.Blueprint) { table.ID(); table.String("title") })
		}}}, migrations...),
		Routes: laravel.Routes{Bare: func(route *routing.Router, _ *config.Config) {
			route.Post("/posts", func(r *web.Request) *web.Response {
				post := Post{Title: "Go tags"}
				err := db.Transaction(r, func(ctx context.Context) error {
					if err := model.Create(ctx, &post); err != nil {
						return err
					}
					return tags.From(ctx).Attach(ctx, tags.Owner{Type: "posts", ID: post.ID}, tags.Names("Go", "Web development"), tags.Selection{})
				})
				if err != nil {
					return web.Fail(err)
				}
				return web.JSON(post)
			})
		}},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func ptr[T any](v T) *T { return &v }

func TestBatchResolutionTranslationsAndNamespaces(t *testing.T) {
	client := newApp(t, tags.New())
	ctx := client.Context()
	m := tags.From(ctx)
	first, err := m.Create(ctx, map[string]string{"en": "My tag", "nl": "Mijn label"}, nil)
	must(t, err)
	if first.Slug.V["nl"] != "mijn-label" || *first.OrderColumn != 1 {
		t.Fatalf("unexpected tag: %+v", first)
	}
	resolved, err := m.FindOrCreate(ctx, []tags.Ref{{ID: first.ID}, {Name: "my-tag"}, {Name: "New tag"}, {Name: "New tag"}}, tags.Selection{})
	must(t, err)
	if len(resolved) != 4 || resolved[0].ID != first.ID || resolved[1].ID != first.ID || resolved[2].ID != resolved[3].ID {
		t.Fatalf("resolution: %+v", resolved)
	}
	typed, err := m.FindOrCreate(ctx, tags.Names("My tag"), tags.Selection{Type: ptr("news")})
	must(t, err)
	if typed[0].ID == first.ID {
		t.Fatal("typed tag reused untyped tag")
	}
	mixed, err := m.FindOrCreate(ctx, []tags.Ref{{ID: typed[0].ID}, {Name: "My tag"}}, tags.Selection{})
	must(t, err)
	if mixed[0].ID != typed[0].ID || mixed[1].ID != first.ID {
		t.Fatalf("mixed IDs crossed namespace: %+v", mixed)
	}
	translated, err := m.Find(ctx, "mijn-label", tags.Selection{Locale: "nl"})
	must(t, err)
	if translated.ID != first.ID {
		t.Fatal("slug lookup did not use requested locale")
	}
	_, err = m.Find(ctx, "My tag", tags.Selection{Locale: "fr"})
	if !db.IsNotFound(err) {
		t.Fatalf("lookup must not fall back: %v", err)
	}
	first.Name.V["fr"] = "Mon étiquette"
	must(t, m.Save(ctx, &first))
	loaded, err := m.Find(ctx, "Mon étiquette", tags.Selection{Locale: "fr"})
	must(t, err)
	if loaded.Slug.V["fr"] != "mon-etiquette" || loaded.Name.V["nl"] != "Mijn label" {
		t.Fatalf("translation not persisted: %+v", loaded)
	}
	owner := tags.Owner{Type: "posts", ID: 42}
	must(t, m.Attach(ctx, owner, []tags.Ref{{ID: first.ID}}, tags.Selection{}))
	view, err := m.Translated(ctx, owner, tags.Selection{Locale: "fr"})
	must(t, err)
	if len(view) != 1 || view[0].NameTranslated == nil || *view[0].NameTranslated != "Mon étiquette" || view[0].Tag.Name.V["nl"] != "Mijn label" {
		t.Fatalf("translated view: %+v", view)
	}
	view, err = m.Translated(ctx, owner, tags.Selection{Locale: "de"})
	must(t, err)
	if view[0].NameTranslated != nil || view[0].SlugTranslated != nil {
		t.Fatalf("translated view fell back: %+v", view)
	}
	containing, err := m.Containing("MY", tags.Selection{AnyType: true}).Get(ctx)
	must(t, err)
	if len(containing) != 2 {
		t.Fatalf("case-insensitive search: %+v", containing)
	}
	types, err := m.Types(ctx)
	must(t, err)
	if len(types) != 2 || types[0] != nil || types[1] == nil || *types[1] != "news" {
		t.Fatalf("types: %+v", types)
	}
	client.AssertDatabaseCount("tags", 3)
}

func TestAssignmentsAreIdempotentAtomicAndMorphScoped(t *testing.T) {
	client := newApp(t, tags.New())
	client.PostJSON("/posts", map[string]string{}).AssertOK().AssertSee("Go tags")
	ctx := client.Context()
	m := tags.From(ctx)
	post, err := model.Query[Post]().First(ctx)
	must(t, err)
	owner := tags.Owner{Type: "posts", ID: post.ID}
	other := tags.Owner{Type: "photos", ID: post.ID}
	must(t, m.Attach(ctx, owner, tags.Names("Go", "Go"), tags.Selection{}))
	must(t, m.Attach(ctx, other, tags.Names("Go"), tags.Selection{}))
	must(t, m.Attach(ctx, owner, tags.Names("Headline"), tags.Selection{Type: ptr("news")}))
	client.AssertDatabaseCount("taggables", 4)
	must(t, m.SyncWithType(ctx, owner, tags.Names("Replacement"), tags.Selection{}))
	attached, err := m.Tags(owner, tags.Selection{AnyType: true}).Get(ctx)
	must(t, err)
	if len(attached) != 2 || attached[0].Name.V["en"] != "Headline" || attached[1].Name.V["en"] != "Replacement" {
		t.Fatalf("typed sync removed other namespace: %+v", attached)
	}
	err = m.SyncWithType(ctx, owner, []tags.Ref{{Name: "Rolled back"}, {ID: attached[0].ID}}, tags.Selection{})
	if !errors.Is(err, tags.ErrTypeMismatch) {
		t.Fatalf("type mismatch: %v", err)
	}
	client.AssertDatabaseCount("tags", 4)
	client.AssertDatabaseCount("taggables", 3)
	must(t, m.Detach(ctx, owner, tags.Names("Unknown"), tags.Selection{}))
	has, err := m.HasTag(ctx, owner, tags.Ref{Name: "Headline"}, tags.Selection{Type: ptr("news")})
	must(t, err)
	if !has {
		t.Fatal("lost typed tag")
	}
	must(t, m.Sync(ctx, owner, tags.Names("Only"), tags.Selection{}))
	client.AssertDatabaseCount("taggables", 2)
	must(t, model.Delete(ctx, &post))
	client.AssertDatabaseCount("taggables", 1)
	has, err = m.HasTag(ctx, other, tags.Ref{Name: "Go"}, tags.Selection{})
	must(t, err)
	if !has {
		t.Fatal("cleanup crossed morph boundary")
	}
	goTag, err := m.Find(ctx, "Go", tags.Selection{})
	must(t, err)
	must(t, m.Delete(ctx, &goTag))
	client.AssertDatabaseCount("taggables", 0)
}

func TestOwnerFiltersHandleMissingNamesTypesAndEmptySets(t *testing.T) {
	client := newApp(t, tags.New())
	ctx := client.Context()
	m := tags.From(ctx)
	posts := []Post{{Title: "both"}, {Title: "one"}, {Title: "typed"}, {Title: "none"}}
	for i := range posts {
		must(t, model.Create(ctx, &posts[i]))
	}
	must(t, m.Attach(ctx, tags.Owner{Type: "posts", ID: posts[0].ID}, tags.Names("Alpha", "Beta"), tags.Selection{}))
	must(t, m.Attach(ctx, tags.Owner{Type: "posts", ID: posts[1].ID}, tags.Names("Alpha"), tags.Selection{}))
	must(t, m.Attach(ctx, tags.Owner{Type: "posts", ID: posts[2].ID}, tags.Names("Alpha"), tags.Selection{Type: ptr("news")}))
	must(t, m.Attach(ctx, tags.Owner{Type: "photos", ID: posts[3].ID}, tags.Names("Alpha", "Beta"), tags.Selection{}))
	for _, test := range []struct {
		name      string
		refs      []tags.Ref
		selection tags.Selection
		mode      tags.Match
		want      []string
	}{
		{"any", tags.Names("Alpha", "Missing"), tags.Selection{}, tags.Any, []string{"both", "one"}},
		{"all", tags.Names("Alpha", "Beta"), tags.Selection{}, tags.All, []string{"both"}},
		{"missing", tags.Names("Alpha", "Missing"), tags.Selection{}, tags.All, []string{}},
		{"without", tags.Names("Alpha"), tags.Selection{}, tags.Without, []string{"typed", "none"}},
		{"any type", tags.Names("Alpha"), tags.Selection{AnyType: true}, tags.Any, []string{"both", "one", "typed"}},
		{"all any type", tags.Names("Alpha"), tags.Selection{AnyType: true}, tags.All, []string{}},
		{"typed", tags.Names("Alpha"), tags.Selection{Type: ptr("news")}, tags.All, []string{"typed"}},
		{"empty any", nil, tags.Selection{}, tags.Any, []string{}},
		{"empty all", nil, tags.Selection{}, tags.All, []string{"both", "one", "typed", "none"}},
		{"empty without", nil, tags.Selection{}, tags.Without, []string{"both", "one", "typed", "none"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			query, err := m.Filter(ctx, model.Query[Post](), "posts.id", "posts", test.refs, test.selection, test.mode)
			must(t, err)
			found, err := query.OrderBy("id").Get(ctx)
			must(t, err)
			titles := make([]string, len(found))
			for i := range found {
				titles[i] = found[i].Title
			}
			if !reflect.DeepEqual(titles, test.want) {
				t.Fatalf("got %v, want %v", titles, test.want)
			}
		})
	}
	q, err := m.FilterTypes(ctx, model.Query[Post](), "posts.id", "posts", []string{"news"})
	must(t, err)
	found, err := q.Get(ctx)
	must(t, err)
	if len(found) != 1 || found[0].ID != posts[2].ID {
		t.Fatalf("types filter: %+v", found)
	}
	client.AssertDatabaseCount("tags", 3)
}

func TestOrderingAndValidation(t *testing.T) {
	client := newApp(t, tags.New())
	ctx := client.Context()
	m := tags.From(ctx)
	created, err := m.FindOrCreate(ctx, tags.Names("one", "two", "three"), tags.Selection{})
	must(t, err)
	ids := []int64{created[2].ID, created[0].ID, created[1].ID}
	must(t, m.SetOrder(ctx, ids))
	must(t, m.Move(ctx, created[1].ID, -100))
	must(t, m.SwapOrder(ctx, created[0].ID, created[2].ID))
	found, err := m.Query(tags.Selection{}).Get(ctx)
	must(t, err)
	if found[0].ID != created[1].ID || found[1].ID != created[0].ID || found[2].ID != created[2].ID {
		t.Fatalf("order: %+v", found)
	}
	if !errors.Is(m.SetOrder(ctx, []int64{created[0].ID, created[0].ID}), tags.ErrInvalidOrder) {
		t.Fatal("duplicate order accepted")
	}
	if !db.IsNotFound(m.SetOrder(ctx, []int64{created[2].ID, 99999})) {
		t.Fatal("missing order accepted")
	}
	for _, names := range []map[string]string{nil, {"en": " "}, {"en->secret": "bad"}} {
		if _, err := m.Create(ctx, names, nil); err == nil {
			t.Fatalf("invalid translations accepted: %v", names)
		}
	}
	_, err = m.FindOrCreate(ctx, tags.Names("must roll back", " "), tags.Selection{})
	if !errors.Is(err, tags.ErrInvalidNames) {
		t.Fatalf("batch validation: %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := m.Find(ctx, "one", tags.Selection{Locale: "en->private"}); !errors.Is(err, tags.ErrInvalidLocale) {
		t.Fatalf("invalid locale: %v", err)
	}
	if _, err := m.FindOrCreate(canceled, tags.Names("canceled"), tags.Selection{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	client.AssertDatabaseCount("tags", 3)
}

func TestModelTagsUseNativeRelationships(t *testing.T) {
	client := newApp(t, tags.New())
	ctx := client.Context()
	post := Post{Title: "Model tags"}
	if err := tags.Attach(ctx, &post, tags.Names("unsaved")); err == nil {
		t.Fatal("unsaved model accepted")
	}
	if _, err := tags.For[Post](ctx, nil); err == nil {
		t.Fatal("nil model accepted")
	}
	must(t, model.Create(ctx, &post))
	must(t, tags.Attach(ctx, &post, tags.Names("Go", "Web development", "Go")))
	bound, err := tags.For(ctx, &post)
	must(t, err)
	must(t, bound.Attach(ctx, tags.Names("Go")))
	must(t, bound.Attach(ctx, tags.Names("Release"), tags.Selection{Type: ptr("news")}))
	count, err := bound.Query().Count(ctx)
	must(t, err)
	if count != 3 {
		t.Fatalf("default bound query excluded typed tags: %d", count)
	}
	must(t, model.Load(ctx, &post, "tags"))
	if len(post.Tags) != 3 {
		t.Fatalf("native tags: %+v", post.Tags)
	}
	loaded, err := model.Query[Post]().With("tags").Find(ctx, post.ID)
	must(t, err)
	if len(loaded.Tags) != 3 {
		t.Fatalf("eager tags: %+v", loaded.Tags)
	}
	must(t, tags.SyncWithType(ctx, &post, tags.Names("Announcement"), tags.Selection{Type: ptr("news")}))
	present, err := tags.HasTag(ctx, &post, tags.Ref{Name: "Announcement"}, tags.Selection{Type: ptr("news")})
	must(t, err)
	if !present {
		t.Fatal("typed sync lost selection")
	}
	present, err = tags.HasTag(ctx, &post, tags.Ref{Name: "Go"})
	must(t, err)
	if !present {
		t.Fatal("typed sync removed untyped tag")
	}
	must(t, tags.Detach(ctx, &post, tags.Names("Announcement"), tags.Selection{Type: ptr("news")}))
	present, err = tags.HasTag(ctx, &post, tags.Ref{Name: "Announcement"}, tags.Selection{Type: ptr("news")})
	must(t, err)
	if present {
		t.Fatal("detach kept assignment")
	}
	must(t, tags.Attach(ctx, &post, tags.Names("Release"), tags.Selection{Type: ptr("news")}))
	must(t, tags.Sync(ctx, &post, tags.Names("Go")))
	present, err = tags.HasTag(ctx, &post, tags.Ref{Name: "Web development"})
	must(t, err)
	if present {
		t.Fatal("sync retained removed tag")
	}
	related, err := model.Related[tags.Tag](&post, "tags").Get(ctx)
	must(t, err)
	if len(related) != 1 || related[0].Name.V["en"] != "Go" {
		t.Fatalf("related tags: %+v", related)
	}
	must(t, tags.DetachAll(ctx, &post))
	left, err := bound.Query().Count(ctx)
	must(t, err)
	if left != 0 {
		t.Fatal("detach left tags attached")
	}
	for _, invalid := range []*Post{nil, {}} {
		for _, write := range []func(context.Context, *Post, []tags.Ref, ...tags.Selection) error{tags.Sync[Post], tags.SyncWithType[Post], tags.Detach[Post]} {
			if err := write(ctx, invalid, tags.Names("invalid")); err == nil {
				t.Fatal("invalid model accepted")
			}
		}
		if err := tags.DetachAll(ctx, invalid); err == nil {
			t.Fatal("invalid model cleanup accepted")
		}
		if has, err := tags.HasTag(ctx, invalid, tags.Ref{Name: "Go"}); has || err == nil {
			t.Fatalf("invalid model check: %v %v", has, err)
		}
	}
}

func TestPackageReuseAndConfigurationPrecedence(t *testing.T) {
	pkg := tags.New()
	app := func(pkg *tags.Package[tags.Tag], locale string) *laraveltest.Client {
		return laraveltest.New(t, laravel.Options{Packages: []laravel.Package{pkg}, Routes: laravel.Routes{Bare: func(r *routing.Router, _ *config.Config) {
			r.Get("/locale", func(r *web.Request) *web.Response { return web.Text(tags.From(r).Locale()) })
		}}}, laraveltest.Env(map[string]string{"TAGS_LOCALE": locale}))
	}
	first := app(pkg, "nl")
	second := app(pkg, "fr")
	first.Get("/locale").AssertOK().AssertSee("nl")
	second.Get("/locale").AssertOK().AssertSee("fr")
	app(tags.New(func(c *tags.Config) { c.Locale = "de" }), "nl").Get("/locale").AssertOK().AssertSee("de")
}

func TestReleasedTranslatableViewsEventsAndPersistence(t *testing.T) {
	var events []translatable.TranslationHasBeenSetEvent
	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{tags.New(func(c *tags.Config) { c.Translations.FallbackLocale = "nl" })},
		Drivers:  []db.Driver{sqlite.Driver},
		Listeners: []laravel.Listener{laravel.Listen(func(_ context.Context, event translatable.TranslationHasBeenSetEvent) error {
			events = append(events, event)
			return nil
		})},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	m := tags.From(ctx)
	tag, err := m.Create(ctx, map[string]string{"nl": "Mijn label"}, nil)
	must(t, err)
	if len(events) != 2 || events[0].Key != "name" || events[1].Key != "slug" || events[1].NewValue != "mijn-label" {
		t.Fatalf("translation events: %+v", events)
	}
	view := m.Translations(&tag)
	name, err := view.GetAttribute(ctx, "name")
	must(t, err)
	if name != "Mijn label" {
		t.Fatalf("configured fallback: %v", name)
	}
	must(t, view.SetTranslation(ctx, "name", "fr", "Mon étiquette"))
	must(t, m.Save(ctx, &tag))
	loaded, err := m.Find(ctx, "mon-etiquette", tags.Selection{Locale: "fr"})
	must(t, err)
	if loaded.Name.V["nl"] != "Mijn label" || loaded.Name.V["fr"] != "Mon étiquette" {
		t.Fatalf("translation persistence: %+v", loaded)
	}
	_, err = m.Find(ctx, "Mijn label", tags.Selection{Locale: "de"})
	if !db.IsNotFound(err) {
		t.Fatalf("tag lookup used presentation fallback: %v", err)
	}
	if err := view.SetTranslation(ctx, "name", "en", 123); !errors.Is(err, tags.ErrInvalidNames) {
		t.Fatalf("non-string tag translation accepted: %v", err)
	}
	client.AssertDatabaseCount("tags", 1)
}
