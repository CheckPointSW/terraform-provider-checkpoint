package checkpoint

import "testing"

func TestToInt(t *testing.T) {
	tests := []struct {
		name string
		raw  interface{}
		want int
		ok   bool
	}{
		{"JSON number", 24.0, 24, true},
		{"numeric string", "24", 24, true},
		{"padded string", " 24 ", 24, true},
		{"zero number", 0.0, 0, true},
		{"zero string", "0", 0, true},
		{"negative string", "-1", -1, true},
		{"default sentinel", "default", 0, false},
		{"never sentinel", "never", 0, false},
		{"empty string", "", 0, false},
		{"nil", nil, 0, false},
		{"boolean", true, 0, false},
		{"object", map[string]interface{}{"value": 24.0}, 0, false},
		{"list", []interface{}{24.0}, 0, false},
		{"partly numeric string", "24days", 0, false},
		{"fractional string", "24.5", 0, false},
		{"overflow string", "99999999999999999999999999999999", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := toInt(tt.raw)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Errorf("toInt(%#v) = (%d, %t), want (%d, %t)", tt.raw, got, ok, tt.want, tt.ok)
			}
		})
	}
}
