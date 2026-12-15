package postgres

import (
	"strings"
	"testing"

	sq "github.com/Masterminds/squirrel"
)

func TestLookupEmptyColumn(t *testing.T) {
	t.Parallel()

	type build func(sq.SelectBuilder, []string) (sq.SelectBuilder, error)

	tests := []struct {
		name   string
		build  build
		from   string
		fields []string
		want   string
	}{
		{
			name:   "status empty",
			build:  buildStatusSelectColumnsAndPlan,
			from:   "cases.status AS s",
			fields: []string{"id", "name", "empty"},
			want:   "NOT EXISTS (SELECT 1 FROM cases.status_condition c WHERE c.status_id = s.id AND c.dc = s.dc) AS empty",
		},
		{
			name:   "status without empty",
			build:  buildStatusSelectColumnsAndPlan,
			from:   "cases.status AS s",
			fields: []string{"id", "name"},
		},
		{
			name:   "close reason group empty",
			build:  buildCloseReasonGroupSelectColumns,
			from:   "cases.close_reason_group AS g",
			fields: []string{"id", "name", "empty"},
			want:   "NOT EXISTS (SELECT 1 FROM cases.close_reason c WHERE c.close_reason_id = g.id AND c.dc = g.dc) AS empty",
		},
		{
			name:   "close reason group without empty",
			build:  buildCloseReasonGroupSelectColumns,
			from:   "cases.close_reason_group AS g",
			fields: []string{"id", "name"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			query, err := tt.build(sq.Select().From(tt.from), tt.fields)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			sql, _, err := query.ToSql()
			if err != nil {
				t.Fatalf("to sql: %v", err)
			}

			if tt.want == "" {
				if strings.Contains(sql, " AS empty") {
					t.Errorf("unexpected empty column in %q", sql)
				}

				return
			}

			if !strings.Contains(sql, tt.want) {
				t.Errorf("sql %q does not contain %q", sql, tt.want)
			}
		})
	}
}
