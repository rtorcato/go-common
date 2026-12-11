package env

import "testing"

const key = "GO_COMMON_ENV_TEST"

func TestString(t *testing.T) {
	tests := []struct {
		name     string
		set      bool
		value    string
		fallback string
		want     string
	}{
		{name: "unset uses fallback", fallback: "dev", want: "dev"},
		{name: "empty uses fallback", set: true, value: "", fallback: "dev", want: "dev"},
		{name: "set wins", set: true, value: "prod", fallback: "dev", want: "prod"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.set {
				t.Setenv(key, tt.value)
			}
			if got := String(key, tt.fallback); got != tt.want {
				t.Errorf("String(%q, %q) = %q, want %q", key, tt.fallback, got, tt.want)
			}
		})
	}
}

func TestBool(t *testing.T) {
	tests := []struct {
		name     string
		set      bool
		value    string
		fallback bool
		want     bool
	}{
		{name: "unset uses fallback", fallback: true, want: true},
		{name: "empty uses fallback", set: true, value: "", fallback: true, want: true},
		{name: "true", set: true, value: "true", want: true},
		{name: "one", set: true, value: "1", want: true},
		{name: "false overrides fallback", set: true, value: "false", fallback: true, want: false},
		{name: "invalid uses fallback", set: true, value: "yes please", fallback: true, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.set {
				t.Setenv(key, tt.value)
			}
			if got := Bool(key, tt.fallback); got != tt.want {
				t.Errorf("Bool(%q, %v) = %v, want %v", key, tt.fallback, got, tt.want)
			}
		})
	}
}
