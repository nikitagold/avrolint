package rules

import "testing"

func TestMatchesStyle(t *testing.T) {
	cases := []struct {
		name  string
		style NamingStyle
		want  bool
	}{
		{"MyRecord", StylePascalCase, true},
		{"myRecord", StylePascalCase, false},
		{"My_Record", StylePascalCase, false},
		{"myField", StyleCamelCase, true},
		{"MyField", StyleCamelCase, false},
		{"my_field", StyleSnakeCase, true},
		{"my__field", StyleSnakeCase, false},
		{"My_Field", StyleSnakeCase, false},
		{"MY_FIELD", StyleUpperSnakeCase, true},
		{"MY_FIELD_2", StyleUpperSnakeCase, true},
		{"My_Field", StyleUpperSnakeCase, false},
		{"", StylePascalCase, false},
		{"X", NamingStyle("bogus"), false},
	}
	for _, tc := range cases {
		t.Run(tc.name+"/"+string(tc.style), func(t *testing.T) {
			if got := matchesStyle(tc.name, tc.style); got != tc.want {
				t.Errorf("matchesStyle(%q,%q)=%v, want %v", tc.name, tc.style, got, tc.want)
			}
		})
	}
}

func TestEffectiveNamespaceAndSimpleName(t *testing.T) {
	cases := []struct {
		name, namespace string
		wantNS, wantSim string
	}{
		{"Foo", "com.acme", "com.acme", "Foo"},
		{"com.acme.Foo", "", "com.acme", "Foo"},
		{"com.acme.Foo", "ignored", "com.acme", "Foo"}, // dotted prefix wins
		{"Foo", "", "", "Foo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := effectiveNamespace(tc.name, tc.namespace); got != tc.wantNS {
				t.Errorf("effectiveNamespace(%q,%q)=%q, want %q", tc.name, tc.namespace, got, tc.wantNS)
			}
			if got := simpleName(tc.name); got != tc.wantSim {
				t.Errorf("simpleName(%q)=%q, want %q", tc.name, got, tc.wantSim)
			}
		})
	}
}
