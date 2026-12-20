package tripo3d

import "testing"

func TestBalance(t *testing.T) {
	type args struct {
		apiKey string
	}
	tests := []struct {
		name    string
		args    args
		want    float64
		wantErr bool
	}{
		{
			name: "Balance",
			args: args{""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Balance(tt.args.apiKey)
			if err != nil {
				t.Errorf("Balance() error = %v", err)
				return
			}
			t.Logf("Balance() got = %v", got)
		})
	}
}
