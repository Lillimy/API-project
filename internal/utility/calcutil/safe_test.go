package calcutil

import "testing"

func TestGetFloat(t *testing.T) {
	tests := []struct {
		name   string
		data   map[string]interface{}
		key    string
		want   float64
		wantOK bool
	}{
		{
			name:   "valid float",
			data:   map[string]interface{}{"pm25": 12.5},
			key:    "pm25",
			want:   12.5,
			wantOK: true,
		},
		{
			name:   "missing key",
			data:   map[string]interface{}{},
			key:    "pm25",
			want:   0,
			wantOK: false,
		},
		{
			name:   "wrong type",
			data:   map[string]interface{}{"pm25": "bad"},
			key:    "pm25",
			want:   0,
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := GetFloat(tt.data, tt.key)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Fatalf("got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetString(t *testing.T) {
	tests := []struct {
		name   string
		data   map[string]interface{}
		key    string
		want   string
		wantOK bool
	}{
		{
			name:   "valid string",
			data:   map[string]interface{}{"level": "Good"},
			key:    "level",
			want:   "Good",
			wantOK: true,
		},
		{
			name:   "missing key",
			data:   map[string]interface{}{},
			key:    "level",
			want:   "",
			wantOK: false,
		},
		{
			name:   "wrong type",
			data:   map[string]interface{}{"level": 123},
			key:    "level",
			want:   "",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := GetString(tt.data, tt.key)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if got != tt.want {
				t.Fatalf("got = %q, want %q", got, tt.want)
			}
		})
	}
}
