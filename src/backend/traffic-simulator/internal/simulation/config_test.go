package simulation

import "testing"

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
	}{
		{name: "valid config", config: Config{RequestsPerSecond: 5, Mix: Mix{Create: 20, Redirect: 55, NotFound: 15, Invalid: 10}}, wantErr: false},
		{name: "zero rps", config: Config{RequestsPerSecond: 0, Mix: Mix{Create: 1}}, wantErr: false},
		{name: "max rps", config: Config{RequestsPerSecond: MaxRPS, Mix: Mix{Create: 1}}, wantErr: false},
		{name: "only one weight", config: Config{RequestsPerSecond: 5, Mix: Mix{Invalid: 1}}, wantErr: false},
		{name: "negative rps", config: Config{RequestsPerSecond: -1, Mix: Mix{Create: 1}}, wantErr: true},
		{name: "rps above max", config: Config{RequestsPerSecond: MaxRPS + 1, Mix: Mix{Create: 1}}, wantErr: true},
		{name: "negative create", config: Config{RequestsPerSecond: 5, Mix: Mix{Create: -1, Redirect: 1}}, wantErr: true},
		{name: "negative redirect", config: Config{RequestsPerSecond: 5, Mix: Mix{Create: 1, Redirect: -1}}, wantErr: true},
		{name: "negative not_found", config: Config{RequestsPerSecond: 5, Mix: Mix{Create: 1, NotFound: -1}}, wantErr: true},
		{name: "negative invalid", config: Config{RequestsPerSecond: 5, Mix: Mix{Create: 1, Invalid: -1}}, wantErr: true},
		{name: "max weight", config: Config{RequestsPerSecond: 5, Mix: Mix{Create: MaxWeight}}, wantErr: false},
		{name: "weight above max", config: Config{RequestsPerSecond: 5, Mix: Mix{Create: MaxWeight + 1}}, wantErr: true},
		{name: "all weights zero", config: Config{RequestsPerSecond: 5, Mix: Mix{}}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
