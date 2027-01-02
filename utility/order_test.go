package utility

import "testing"

func TestWithIDTiebreaker(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty", input: "", want: ""},
		{name: "default gmt_create desc", input: "gmt_create desc", want: "gmt_create desc, id asc"},
		{name: "explicit gmt_create asc", input: "gmt_create asc", want: "gmt_create asc, id desc"},
		{name: "uppercase DESC", input: "gmt_modify DESC", want: "gmt_modify DESC, id asc"},
		{name: "uppercase ASC", input: "total_amount ASC", want: "total_amount ASC, id desc"},
		{name: "omitted direction defaults to SQL asc", input: "gmt_create", want: "gmt_create, id desc"},
		{name: "multi-column metric_event default", input: "gmt_create desc, charge_status asc", want: "gmt_create desc, charge_status asc, id asc"},
		{name: "id desc unchanged", input: "id desc", want: "id desc"},
		{name: "id asc unchanged", input: "id asc", want: "id asc"},
		{name: "ID uppercase unchanged", input: "ID DESC", want: "ID DESC"},
		{name: "backtick id unchanged", input: "`id` desc", want: "`id` desc"},
		{name: "already has id tiebreaker", input: "gmt_create desc, id asc", want: "gmt_create desc, id asc"},
		{name: "table qualified id already present", input: "a.gmt_create desc, a.id asc", want: "a.gmt_create desc, a.id asc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WithIDTiebreaker(tt.input)
			if got != tt.want {
				t.Fatalf("WithIDTiebreaker(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestWithTiebreakerQualified(t *testing.T) {
	tests := []struct {
		name  string
		input string
		idCol string
		want  string
	}{
		{name: "qualified desc", input: "inv.gmt_create desc", idCol: "inv.id", want: "inv.gmt_create desc, inv.id asc"},
		{name: "qualified asc", input: "inv.gmt_create asc", idCol: "inv.id", want: "inv.gmt_create asc, inv.id desc"},
		{name: "qualified already id", input: "inv.id desc", idCol: "inv.id", want: "inv.id desc"},
		{name: "empty idCol falls back to id", input: "gmt_create desc", idCol: "", want: "gmt_create desc, id asc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := WithTiebreaker(tt.input, tt.idCol)
			if got != tt.want {
				t.Fatalf("WithTiebreaker(%q, %q) = %q, want %q", tt.input, tt.idCol, got, tt.want)
			}
		})
	}
}

func TestIDTiebreakerDirection(t *testing.T) {
	if got := IDTiebreakerDirection("gmt_create desc"); got != "asc" {
		t.Fatalf("got %q, want asc", got)
	}
	if got := IDTiebreakerDirection("gmt_create asc"); got != "desc" {
		t.Fatalf("got %q, want desc", got)
	}
	if got := IDTiebreakerDirection("plan_name DESC"); got != "asc" {
		t.Fatalf("got %q, want asc", got)
	}
	if got := IDTiebreakerDirection(""); got != "asc" {
		t.Fatalf("got %q, want asc", got)
	}
}

func TestResolveOrderAndSafeOrder(t *testing.T) {
	allowed := OrderFields{
		"gmt_create": "gmt_create",
		"user_id":    "id",
		"amount":     "a.total_amount",
	}
	const defaultOrder = "gmt_create desc"

	valid := []struct {
		field, direction, want string
	}{
		{"", "", defaultOrder},
		{"", "asc", defaultOrder}, // compatibility: sortType ignored without sortField
		{"", "DESC", defaultOrder},
		{"gmt_create", "", "gmt_create desc"},
		{"gmt_create", "asc", "gmt_create asc"},
		{"gmt_create", "DESC", "gmt_create desc"},
		{" gmt_create ", " asc ", "gmt_create asc"},
		{"user_id", "asc", "id asc"},
		{"amount", "desc", "a.total_amount desc"},
	}
	for _, tt := range valid {
		got, err := ResolveOrder(tt.field, tt.direction, defaultOrder, allowed)
		if err != nil {
			t.Fatalf("ResolveOrder(%q, %q) unexpected error: %v", tt.field, tt.direction, err)
		}
		if got != tt.want {
			t.Fatalf("ResolveOrder(%q, %q) = %q, want %q", tt.field, tt.direction, got, tt.want)
		}
		if safe := SafeOrder(tt.field, tt.direction, defaultOrder, allowed); safe != tt.want {
			t.Fatalf("SafeOrder(%q, %q) = %q, want %q", tt.field, tt.direction, safe, tt.want)
		}
		if asserted := AssertOrder(tt.field, tt.direction, defaultOrder, allowed); asserted != tt.want {
			t.Fatalf("AssertOrder(%q, %q) = %q, want %q", tt.field, tt.direction, asserted, tt.want)
		}
	}

	// Multi-column static default order must be preserved verbatim when no sort params are given.
	const multiDefault = "gmt_create desc, charge_status asc"
	if got, err := ResolveOrder("", "", multiDefault, allowed); err != nil || got != multiDefault {
		t.Fatalf("ResolveOrder multi-column default = %q, %v; want %q", got, err, multiDefault)
	}
	if got := SafeOrder("", "", multiDefault, allowed); got != multiDefault {
		t.Fatalf("SafeOrder multi-column default = %q, want %q", got, multiDefault)
	}
	if got := AssertOrder("", "asc", multiDefault, allowed); got != multiDefault {
		t.Fatalf("AssertOrder multi-column default = %q, want %q", got, multiDefault)
	}

	// Injection payloads and near-miss substrings must never reach the SQL clause.
	attacks := []struct {
		field, direction string
	}{
		{"IF(1=1,SLEEP(2),0)", ""},
		{"gmt_create,IF(1=1,SLEEP(2),0)", ""},
		{"gmt_create desc; DROP TABLE invoice", ""},
		{"gmt_crea", ""}, // substring of an allowed field
		{"GMT_CREATE", ""},
		{"gmt_create` desc", ""},
		{"gmt_create", "asc, (SELECT SLEEP(2))"},
		{"gmt_create", "desc; DROP TABLE invoice"},
		{"gmt_create", "a"}, // substring of "asc|desc"
		{"gmt_create", "d"},
		{"id", ""}, // not in allowed map
	}
	for _, tt := range attacks {
		if got, err := ResolveOrder(tt.field, tt.direction, defaultOrder, allowed); err == nil {
			t.Fatalf("ResolveOrder(%q, %q) accepted injection: %q", tt.field, tt.direction, got)
		}
		if got := SafeOrder(tt.field, tt.direction, defaultOrder, allowed); got != defaultOrder {
			t.Fatalf("SafeOrder(%q, %q) = %q, want default %q", tt.field, tt.direction, got, defaultOrder)
		}
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("AssertOrder(%q, %q) did not reject invalid input", tt.field, tt.direction)
				}
			}()
			AssertOrder(tt.field, tt.direction, defaultOrder, allowed)
		}()
	}
}

func TestResolveOrderRejectsUnsafeMappedColumn(t *testing.T) {
	bad := OrderFields{"bad": "gmt_create; SELECT SLEEP(2)"}
	if got, err := ResolveOrder("bad", "asc", "gmt_create desc", bad); err == nil {
		t.Fatalf("unsafe mapped column accepted: %q", got)
	}
	if got := SafeOrder("bad", "asc", "gmt_create desc", bad); got != "gmt_create desc" {
		t.Fatalf("SafeOrder returned %q, want default", got)
	}
}

// Only invoice list and user churn list historically honored sortType without
// sortField; verify the opt-in variants preserve that behavior safely.
func TestOrderWithSortType(t *testing.T) {
	allowed := OrderFields{"gmt_create": "gmt_create"}
	const defaultOrder = "gmt_create desc, charge_status asc"

	for _, tt := range []struct {
		field, direction, want string
	}{
		{"", "", defaultOrder},
		{"", "asc", "gmt_create asc"},
		{"", "DESC", "gmt_create desc"},
		{"gmt_create", "asc", "gmt_create asc"},
		{"gmt_create", "", "gmt_create desc"},
	} {
		got, err := ResolveOrderWithSortType(tt.field, tt.direction, defaultOrder, allowed)
		if err != nil || got != tt.want {
			t.Fatalf("ResolveOrderWithSortType(%q, %q) = %q, %v; want %q", tt.field, tt.direction, got, err, tt.want)
		}
		if safe := SafeOrderWithSortType(tt.field, tt.direction, defaultOrder, allowed); safe != tt.want {
			t.Fatalf("SafeOrderWithSortType(%q, %q) = %q, want %q", tt.field, tt.direction, safe, tt.want)
		}
		if asserted := AssertOrderWithSortType(tt.field, tt.direction, defaultOrder, allowed); asserted != tt.want {
			t.Fatalf("AssertOrderWithSortType(%q, %q) = %q, want %q", tt.field, tt.direction, asserted, tt.want)
		}
	}

	for _, tt := range []struct{ field, direction string }{
		{"IF(1=1,SLEEP(2),0)", ""},
		{"", "desc; SELECT SLEEP(2)"},
		{"", "a"},
		{"gmt_create", "asc, (SELECT SLEEP(2))"},
	} {
		if got, err := ResolveOrderWithSortType(tt.field, tt.direction, defaultOrder, allowed); err == nil {
			t.Fatalf("ResolveOrderWithSortType(%q, %q) accepted injection: %q", tt.field, tt.direction, got)
		}
		if got := SafeOrderWithSortType(tt.field, tt.direction, defaultOrder, allowed); got != defaultOrder {
			t.Fatalf("SafeOrderWithSortType(%q, %q) = %q, want default", tt.field, tt.direction, got)
		}
		func() {
			defer func() {
				if recover() == nil {
					t.Fatalf("AssertOrderWithSortType(%q, %q) did not reject invalid input", tt.field, tt.direction)
				}
			}()
			AssertOrderWithSortType(tt.field, tt.direction, defaultOrder, allowed)
		}()
	}
}
