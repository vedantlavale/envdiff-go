package envdiff
import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Env
		wantErr bool
	}{
		{
			name: "simple key values",
			input: "API_URL=http://localhost\nDEBUG=true\n",
			want: Env{
				"API_URL": "http://localhost",
				"DEBUG":   "true",
			},
		},
		{
			name: "comments and blanks",
			input: "\n# comment\nAPI_KEY=secret\n",
			want: Env{"API_KEY": "secret"},
		},
		{
			name: "quoted value",
			input: `NAME="hello world"`,
			want: Env{"NAME": "hello world"},
		},
		{
			name:    "invalid line",
			input:   "NOT_VALID",
			wantErr: true,
		},
		{
			name:    "duplicate key",
			input:   "A=1\nA=2\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}