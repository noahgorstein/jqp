package jqplayground

import (
	"strings"
	"testing"
)

func TestFindKey(t *testing.T) {
	for _, tc := range []struct{ query, path, start, end string }{
		{".us", ".", "us", ""},
		{".", ".", "", ""},
		{".users[].e", ". | .users[]", "e", ""},
		{".users[] | .na", ". | .users[] ", "na", ""},
		{"{a: .b", ".", "b", ""},
		{".a.", ". | .a", "", ""},
		{`."first n`, ".", "first n", `"`},
		{`.a."b-`, ". | .a", "b-", `"`},
		{`.["fi`, ". | .", "fi", `"]`},
		{`.users[0]["`, ". | .users[0]", "", `"]`},
	} {
		k, ok := findKey(tc.query)
		if want := (keyInQuery{tc.path, tc.start, tc.end}); !ok || k != want {
			t.Errorf("findKey(%q) = %+v, %v; want %q, %q, %q", tc.query, k, ok, tc.path, tc.start, tc.end)
		}
	}
}

func TestNoKey(t *testing.T) {
	for _, query := range []string{"", "keys", "..", ".a | length", ".a[0]", `["a`, `.a | ["b`, `.a + ["b`, `.."a`, `."a"`} {
		if k, ok := findKey(query); ok {
			t.Errorf("findKey(%q) = %+v: want no key being written", query, k)
		}
	}
}

func TestKeysAt(t *testing.T) {
	values := decodeValues([]byte(`{"users":[{"name":"ann"},{"age":3},5]}
{"users":[{"email":"b@x"}]}
not json`), completionValues)
	if len(values) != 2 {
		t.Fatalf("decoded %d values; want the 2 before the text", len(values))
	}
	if got := strings.Join(keysAt(".users[]", values), " "); got != "age email name" {
		t.Errorf("keys of .users[] = %q; want those of every object it gives, sorted", got)
	}
	if got := keysAt(".users[", values); got != nil {
		t.Errorf("keys of a query that doesn't parse = %q; want none", got)
	}
}

func TestCompletions(t *testing.T) {
	keys := []string{"name", "names", "na me", "nb", "2na", `na"me`}
	for _, tc := range []struct{ query, want string }{
		{".users[] | .na", ".users[] | .name,.users[] | .names"},
		{`."na`, `."name",."names",."na me"`},
		{`.["na me`, `.["na me"]`},
	} {
		k, _ := findKey(tc.query)
		if got := strings.Join(k.completions(tc.query, keys), ","); got != tc.want {
			t.Errorf("completions of %q = %q; want %q", tc.query, got, tc.want)
		}
	}
}

func TestKeysWhereValuesStart(t *testing.T) {
	values := decodeValues([]byte(`{"a":{"x":1},"name":"n","users":[{"age":3}]}`), completionValues)
	for _, tc := range []struct{ query, keys string }{
		{".a.", "x"},
		{".a | .", "x"},
		{".a |= .", "x"},
		{".a, .", "a name users"},
		{".a + .", "a name users"},
		{".name == .", "a name users"},
		{"if .a then .", "a name users"},
		{"try .", "a name users"},
		{"{k: .", "a name users"},
		{".users[] | select(.age > .", "age"},
		{".users | map(.", "age"},
		{".users | sort_by(.", "age"},
		{".band.", ""},
		{"[.a.", "x"},
		{"{k: .a.", "x"},
		{".users | map(.a.", ""},
		{`.["a"].`, "x"},
		{`.a as $v | $v.`, "x"},
		{`first(.a).`, "x"},
		{"(.users | length) + .", "a name users"},
		{".users | map(.a | .", ""},
		{"[.users[] | .", "age"},
		{".users | map(.age | .", ""},
		{`.users[] | select(.age | . > 1) and .`, "age"},
		{`"|" + .`, "a name users"},
		{"limit(1; .users[] | .", "age"},
		{"{k: .a | .", "x"},
		{"{k: .a | .x, j: .", "a name users"},
		{"def f: .a | .x; .", "a name users"},
		{"[.a, .users | .", "x"},
		{`"\(.a | .x)" + .`, "a name users"},
	} {
		k, ok := findKey(tc.query)
		if got := strings.Join(keysAt(k.path, values), " "); !ok || got != tc.keys {
			t.Errorf("keys after %q = %q (path %q); want %q", tc.query, got, k.path, tc.keys)
		}
	}
}
