package phone_test

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	phone "github.com/f4llenz/laravel-phone-go"
)

// Contact is a model with a Number field and a nullable *Number field.
type Contact struct {
	ID    int64         `json:"id"`
	Phone phone.Number  `json:"phone"`
	Alt   *phone.Number `json:"alt"`
}

func (Contact) TableName() string { return "phone_contacts" }

var contactsMigration = db.Migration{
	Name: "2026_12_03_120000_create_phone_contacts_table",
	Run: func(ctx context.Context) error {
		return schema.Create(ctx, "phone_contacts", func(table *schema.Blueprint) {
			table.ID()
			table.String("phone").Nullable()
			table.String("alt").Nullable()
		})
	},
}

// modelApp boots an application on a fresh in-memory SQLite database.
func modelApp(t *testing.T) context.Context {
	t.Helper()
	cfg := laraveltest.Config()
	cfg.Database.URL = "sqlite::memory:"
	return laraveltest.New(t, laravel.Options{
		Config:     cfg,
		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: []db.Migration{contactsMigration},
	}, laraveltest.RefreshDatabase).Context()
}

type storedContact struct {
	Phone *string `db:"phone"`
	Alt   *string `db:"alt"`
}

func TestModelRoundTrip(t *testing.T) {
	t.Parallel()
	be, mobile, ext := parse(t, "012/34.56.78", "BE"), parse(t, "0470 12 34 56", "BE"), parse(t, "+32 12 34 56 78 ext. 12")
	tests := []struct {
		name       string
		contact    Contact
		phone, alt *string // the raw columns; nil is NULL
		want       Contact // what model.Find reads
	}{
		{"both set", Contact{Phone: be, Alt: &mobile}, new("+3212345678"), new("+32470123456"), Contact{Phone: be, Alt: &mobile}},
		{"zero and nil", Contact{}, nil, nil, Contact{}},
		{"zero and a pointer to zero", Contact{Alt: &phone.Number{}}, nil, nil, Contact{}},
		{"extension is not stored", Contact{Phone: ext}, new("+3212345678"), nil, Contact{Phone: be}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := modelApp(t)
			c := tc.contact
			if err := model.Create(ctx, &c); err != nil {
				t.Fatal(err)
			}
			raw, err := db.SelectOne[storedContact](ctx, "select phone, alt from phone_contacts where id = ?", c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if !equalText(raw.Phone, tc.phone) || !equalText(raw.Alt, tc.alt) {
				t.Errorf("stored %v, %v; want %v, %v", text(raw.Phone), text(raw.Alt), text(tc.phone), text(tc.alt))
			}
			got, err := model.Find[Contact](ctx, c.ID)
			if err != nil {
				t.Fatal(err)
			}
			if got.Phone != tc.want.Phone || (got.Alt == nil) != (tc.want.Alt == nil) || got.Alt != nil && *got.Alt != *tc.want.Alt {
				t.Errorf("Find = %v, %v; want %v, %v", got.Phone, got.Alt, tc.want.Phone, tc.want.Alt)
			}
		})
	}
}

func equalText(a, b *string) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }

func text(s *string) string {
	if s == nil {
		return "NULL"
	}
	return *s
}

func TestModelWhere(t *testing.T) {
	t.Parallel()
	ctx := modelApp(t)
	be := parse(t, "+3212345678")
	contacts := []Contact{{Phone: be}, {}, {}}
	for i := range contacts {
		if err := model.Create(ctx, &contacts[i]); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name  string
		query *model.Builder[Contact]
		want  []int64
	}{
		{"WhereEq number", model.Query[Contact]().WhereEq("phone", be), []int64{contacts[0].ID}},
		{"WhereEq zero matches no row", model.Query[Contact]().WhereEq("phone", phone.Number{}), nil},
		{"WhereNull", model.Query[Contact]().WhereNull("phone"), []int64{contacts[1].ID, contacts[2].ID}},
	}
	for _, tc := range tests {
		got, err := tc.query.Get(ctx)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		var ids []int64
		for _, c := range got {
			ids = append(ids, c.ID)
		}
		if !slices.Equal(ids, tc.want) {
			t.Errorf("%s: ids %v, want %v", tc.name, ids, tc.want)
		}
	}
}

func TestModelRead(t *testing.T) {
	t.Parallel()
	tests := []struct {
		stored string
		want   string // E.164 read; "" with ok is the zero Number
		ok     bool
	}{
		{"", "", true},
		{"+32 12 34 56 78", "+3212345678", true},
		{"+5706012345678", "+576012345678", true},
		{"+12005550123", "+12005550123", true},
		{"0123", "", false},
		{"corrupt", "", false},
		{"+320012345678", "", false},
	}
	for _, tc := range tests {
		t.Run(strconv.Quote(tc.stored), func(t *testing.T) {
			t.Parallel()
			ctx := modelApp(t)
			if _, err := db.Exec(ctx, "insert into phone_contacts (id, phone) values (1, ?)", tc.stored); err != nil {
				t.Fatal(err)
			}
			got, err := model.Find[Contact](ctx, 1)
			if !tc.ok {
				if err == nil {
					t.Fatalf("Find = %v, want an error", got.Phone)
				}
				return
			}
			if err != nil || got.Phone.E164() != tc.want {
				t.Fatalf("Find = %v, %v; want %q", got.Phone, err, tc.want)
			}
		})
	}
}

func TestModelSavesAnInvalidNumberItRead(t *testing.T) {
	t.Parallel()
	ctx := modelApp(t)
	if _, err := db.Exec(ctx, "insert into phone_contacts (id, phone) values (1, '+12005550123')"); err != nil {
		t.Fatal(err)
	}
	c, err := model.Find[Contact](ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if c.Phone.IsValid() {
		t.Fatalf("%v reads as valid", c.Phone)
	}
	alt := parse(t, "+32470123456")
	c.Alt = &alt
	if err := model.Save(ctx, &c); err != nil {
		t.Fatal(err)
	}
	raw, err := db.SelectOne[storedContact](ctx, "select phone, alt from phone_contacts where id = 1")
	if err != nil {
		t.Fatal(err)
	}
	if text(raw.Phone) != "+12005550123" || text(raw.Alt) != "+32470123456" {
		t.Errorf("stored %s, %s; want +12005550123, +32470123456", text(raw.Phone), text(raw.Alt))
	}
}

func TestModelJSON(t *testing.T) {
	t.Parallel()
	ctx := modelApp(t)
	c := Contact{Phone: parse(t, "+32 12 34 56 78")}
	if err := model.Create(ctx, &c); err != nil {
		t.Fatal(err)
	}
	got, err := model.Find[Contact](ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"id":1,"phone":"+3212345678","alt":null}`; string(data) != want {
		t.Errorf("JSON %s, want %s", data, want)
	}
}
