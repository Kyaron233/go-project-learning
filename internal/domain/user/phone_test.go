package user

import (
	"errors"
	"testing"
)

func TestPhone_Masked(t *testing.T) {
	tests := []struct {
		name    string
		phone   Phone
		want    string
		wantErr error
	}{
		{
			name:  "mainland valid",
			phone: Phone{Region: Mainland, Number: "13912345678", Carrier: Mobile},
			want:  "139****5678",
		},
		{
			name:  "hongkong valid",
			phone: Phone{Region: HongKong, Number: "51234578", Carrier: Other},
			want:  "51****78",
		},
		{
			name:    "mainland wrong length",
			phone:   Phone{Region: Mainland, Number: "1391234567"},
			wantErr: ErrCorruptedPhone,
		},
		{
			name:    "mainland invalid second digit",
			phone:   Phone{Region: Mainland, Number: "12012345678"},
			wantErr: ErrCorruptedPhone,
		},
		{
			name:    "mainland non-digits",
			phone:   Phone{Region: Mainland, Number: "139abcd5678"},
			wantErr: ErrCorruptedPhone,
		},
		{
			name:    "hongkong wrong length",
			phone:   Phone{Region: HongKong, Number: "512345"},
			wantErr: ErrCorruptedPhone,
		},
		{
			name:    "hongkong invalid prefix",
			phone:   Phone{Region: HongKong, Number: "12345678"},
			wantErr: ErrCorruptedPhone,
		},
		{
			name:    "unknown region",
			phone:   Phone{Region: Overseas, Number: "13912345678"},
			wantErr: ErrCorruptedPhone,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.phone.Masked()
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Masked() err = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("Masked() = %q, want %q", got, tc.want)
			}
		})
	}
}
