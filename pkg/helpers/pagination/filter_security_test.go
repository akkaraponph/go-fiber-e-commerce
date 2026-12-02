package pagination

import (
	"strings"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestFilterSQLSafety(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "host=localhost user=test dbname=test"}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}
	malicious := "id) OR 1=1;--"
	cases := []struct {
		name  string
		apply func(*gorm.DB) *gorm.DB
	}{
		{"exact", func(q *gorm.DB) *gorm.DB { return AddWhereClauseIfNotEmpty(q, malicious, "x", "exact") }},
		{"like", func(q *gorm.DB) *gorm.DB { return AddWhereClauseIfNotEmpty(q, malicious, "x", "like") }},
		{"date", func(q *gorm.DB) *gorm.DB { return AddWhereClauseIfNotEmpty(q, malicious, "x", "date") }},
		{"comma", func(q *gorm.DB) *gorm.DB { return ApplyCommaFilter(q, malicious, "x,y") }},
		{"preload", func(q *gorm.DB) *gorm.DB {
			return ApplyDatetimePreloadFilters(q, CommonTimeFilters{StartDate: "2020-01-01"}, malicious)
		}},
		{"join", func(q *gorm.DB) *gorm.DB {
			return ApplyCommaFilterWithJoin(q, "JOIN users ON true", malicious, "id", "x")
		}},
		{"invalid value", func(q *gorm.DB) *gorm.DB { return ApplyFilter(q, "id", 42, "exact") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := tc.apply(db.Session(&gorm.Session{NewDB: true}).Table("items"))
			if q.Error == nil {
				t.Fatal("expected rejection")
			}
			result := q.Find(&[]struct{}{})
			if result.Error == nil {
				t.Fatal("query must fail closed")
			}
		})
	}
	value := "x' OR 1=1 --"
	q := ApplyCommaFilter(db.Table("items"), "items.id", value).Find(&[]struct{}{})
	if q.Error != nil {
		t.Fatal(q.Error)
	}
	if strings.Contains(q.Statement.SQL.String(), value) || len(q.Statement.Vars) != 1 || q.Statement.Vars[0] != value {
		t.Fatalf("value not bound: SQL=%s vars=%v", q.Statement.SQL.String(), q.Statement.Vars)
	}
}
