package util

import (
	"github.com/Masterminds/squirrel"
	"github.com/webitel/webitel-go-kit/pkg/sqlkit/order"
	"reflect"
	"testing"
)

func TestFormAsCTEs(t *testing.T) {
	type args struct {
		in map[string]squirrel.Sqlizer
	}
	tests := []struct {
		name    string
		args    args
		want    string
		want1   []any
		wantErr bool
	}{
		{
			name: "1",
			args: args{
				in: map[string]squirrel.Sqlizer{
					"my_new_1": squirrel.Select("1", "2", "3", "4", "5", "6").From("table1").Where("id = ?", 1),
					"my_new_2": squirrel.Select("1", "2", "3", "4", "5", "6").From("table2").Where("ver = ?", 2),
					"my_new_3": squirrel.Select("1", "2", "3", "4", "5", "6").From("table3").Where("name = ?", "yehor"),
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctes := make([]*CTE, 0, len(tt.args.in))
			for alias, sqlizer := range tt.args.in {
				ctes = append(ctes, NewCTE(alias, sqlizer))
			}

			sub, a, _ := FormAsCTEs(ctes)
			query, ar, _ := squirrel.Select("one").From("good").Where("name = ?", "yehor").Prefix(sub, a...).PlaceholderFormat(squirrel.Dollar).ToSql()

			t.Log(query, ar)
		})
	}
}

func TestPrepareSearchNumber(t *testing.T) {
	tests := []struct {
		name string
		args string
		want string
	}{
		{
			"1",
			"1234567890",
			"0987654321",
		},
		{
			"2",
			"hello",
			"olleh",
		},
		{
			"3",
			"world",
			"dlrow",
		},
		{
			"4",
			"golang",
			"gnalog",
		},
		{
			"5",
			"backend",
			"dnekcab",
		},
		{
			"6",
			"developer",
			"repoleved",
		},
		{
			"7",
			"application",
			"noitacilppa",
		},
		{
			"8",
			"programming",
			"gnimmargorp",
		},
		{
			"9",
			"example",
			"elpmaxe",
		},
		{
			"10",
			"reverse",
			"esrever",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PrepareSearchNumber(tt.args); got != tt.want {
				t.Errorf("PrepareSearchNumber() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestResolvePaging(t *testing.T) {
	tests := []struct {
		name      string
		size      int
		items     []int
		wantItems []int
		wantNext  bool
	}{
		{
			name: "No paging, all items returned",
			size: -1,
			items: []int{
				1, 2, 3, 4, 5,
			},
			wantItems: []int{
				1, 2, 3, 4, 5,
			},
			wantNext: false,
		},
		{
			name: "Paging with size greater than items",
			size: 10,
			items: []int{
				1, 2, 3,
			},
			wantItems: []int{
				1, 2, 3,
			},
			wantNext: false,
		},
		{
			name: "Paging with size equal to items",
			size: 4,
			items: []int{
				1, 2, 3, 4,
			},
			wantItems: []int{
				1, 2, 3, 4,
			},
			wantNext: false,
		},
		{
			name: "Paging with size less than items",
			size: 4,
			items: []int{
				1, 2, 3, 4, 5, 6,
			},
			wantItems: []int{
				1, 2, 3, 4,
			},
			wantNext: true,
		},
		{
			name: "Paging with size 1",
			size: 1,
			items: []int{
				1, 2, 3, 4, 5, 6,
			},
			wantItems: []int{
				1,
			},
			wantNext: true,
		},
		{
			name:      "Empty items",
			size:      3,
			items:     []int{},
			wantItems: []int{},
			wantNext:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := make([]*int, len(tt.items))
			for i := range tt.items {
				items[i] = &tt.items[i]
			}
			gotItems, gotNext := ResolvePaging(tt.size, items)
			t.Logf("items slice: %p, array: %p\n", &items, items)
			t.Logf("gotItems slice: %p, array: %p\n", &gotItems, gotItems)
			if &items == &gotItems {
				t.Errorf("ResolvePaging() results mutate input parameter, input - %p , output - %p", &items, &gotItems)
			}
			// Convert `gotItems` back to values for comparison.
			gotValues := make([]int, len(gotItems))
			for i := range gotItems {
				gotValues[i] = *gotItems[i]
			}

			if !reflect.DeepEqual(gotValues, tt.wantItems) {
				t.Errorf("ResolvePaging() gotItems = %v, want %v", gotValues, tt.wantItems)
			}

			if !reflect.DeepEqual(gotValues, tt.wantItems) {
				t.Errorf("ResolvePaging() gotItems = %v, want %v", gotValues, tt.wantItems)
			}
			if gotNext != tt.wantNext {
				t.Errorf("ResolvePaging() gotNext = %v, want %v", gotNext, tt.wantNext)
			}
		})
	}
}

func TestParseSearchTerm(t *testing.T) {
	type args struct {
		q string
	}
	tests := []struct {
		name         string
		args         args
		wantS        string
		wantOperator string
	}{
		{
			name: "simple",
			args: args{
				q: "simple",
			},
			wantS:        "%simple%",
			wantOperator: ComparisonILike,
		},
		{
			name: "simple with suffix star",
			args: args{
				q: "simple*",
			},
			wantS:        "%simple%",
			wantOperator: ComparisonILike,
		},
		{
			name: "simple with prefix star",
			args: args{
				q: "*simple",
			},
			wantS:        "%simple%",
			wantOperator: ComparisonILike,
		},
		{
			name: "simple with double star",
			args: args{
				q: "*simple*",
			},
			wantS:        "%simple%",
			wantOperator: ComparisonILike,
		},
		{
			name: "simple with mixed regexp and star",
			args: args{
				q: "/simple*",
			},
			wantS:        "%/simple%",
			wantOperator: ComparisonILike,
		},

		{
			name: "simple with regexp",
			args: args{
				q: "/simple/",
			},
			wantS:        "simple",
			wantOperator: ComparisonRegexp,
		},
		{
			name: "simple with regexp and added star",
			args: args{
				q: "/simple/*",
			},
			wantS:        "simple",
			wantOperator: ComparisonRegexp,
		},
		{
			name: "simple with regexp",
			args: args{
				q: "/simple*/",
			},
			wantS:        "simple*",
			wantOperator: ComparisonRegexp,
		},
		{
			name: "simple with regexp",
			args: args{
				q: "/*simple*/",
			},
			wantS:        "*simple*",
			wantOperator: ComparisonRegexp,
		},
		{
			name: "simple with regexp",
			args: args{
				q: "*simple**",
			},
			wantS:        "%simple*%",
			wantOperator: ComparisonILike,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotS, gotOperator := ParseSearchTerm(tt.args.q)
			if gotS != tt.wantS {
				t.Errorf("ParseSearchTerm() gotS = %v, want %v", gotS, tt.wantS)
			}
			if gotOperator != tt.wantOperator {
				t.Errorf("ParseSearchTerm() gotOperator = %v, want %v", gotOperator, tt.wantOperator)
			}
		})
	}
}

func TestApplySortOrder(t *testing.T) {
	sorter := order.New(order.Columns(map[string]string{"type": "s.type"}), order.WithDefaults(order.Field{Name: "type", Dir: order.Asc}))

	tests := []struct {
		name      string
		sort      string
		sortOrder []string
		wantSQL   string
		wantArgs  []any
	}{
		{
			name:      "asc",
			sort:      "+type",
			sortOrder: []string{"EMAIL", "CHAT"},
			wantSQL:   "SELECT s.id FROM cases.source s ORDER BY array_position($1::text[], (s.type)::text) ASC NULLS LAST, s.type ASC",
			wantArgs:  []any{[]string{"EMAIL", "CHAT"}},
		},
		{
			name:      "desc",
			sort:      "-type",
			sortOrder: []string{"EMAIL", "CHAT"},
			wantSQL:   "SELECT s.id FROM cases.source s ORDER BY array_position($1::text[], (s.type)::text) DESC NULLS LAST, s.type DESC",
			wantArgs:  []any{[]string{"EMAIL", "CHAT"}},
		},
		{
			name:      "value is bound, not inlined",
			sort:      "type",
			sortOrder: []string{"x'); drop table cases.source; --"},
			wantSQL:   "SELECT s.id FROM cases.source s ORDER BY array_position($1::text[], (s.type)::text) ASC NULLS LAST, s.type ASC",
			wantArgs:  []any{[]string{"x'); drop table cases.source; --"}},
		},
		{
			name:      "default sort ignores sort order",
			sortOrder: []string{"EMAIL", "CHAT"},
			wantSQL:   "SELECT s.id FROM cases.source s ORDER BY s.type ASC",
		},
		{
			name:    "no sort order",
			sort:    "-type",
			wantSQL: "SELECT s.id FROM cases.source s ORDER BY s.type DESC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orders, err := sorter.Resolve([]string{tt.sort})
			if err != nil {
				t.Fatalf("Resolve() error = %v", err)
			}

			base := squirrel.Select("s.id").From("cases.source s").PlaceholderFormat(squirrel.Dollar)
			base = ApplySortOrder(base, tt.sort, tt.sortOrder, orders).OrderBy(orders.SQL())

			gotSQL, gotArgs, err := base.ToSql()
			if err != nil {
				t.Fatalf("ToSql() error = %v", err)
			}

			if gotSQL != tt.wantSQL {
				t.Errorf("sql = %q, want %q", gotSQL, tt.wantSQL)
			}

			if !reflect.DeepEqual(gotArgs, tt.wantArgs) && (len(gotArgs) != 0 || len(tt.wantArgs) != 0) {
				t.Errorf("args = %v, want %v", gotArgs, tt.wantArgs)
			}
		})
	}
}
