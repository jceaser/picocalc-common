package common

import "testing"

func TestMin(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		want     int
	}{
		{"first is smaller", 2, 5, 2},
		{"second is smaller", 5, 2, 2},
		{"equal", 3, 3, 3},

		{"first negative is smaller", -2, -5, -5},
		{"second negative is smaller", -5, -2, -5},
		{"equal negatives ", -3, -3, -3},

		{"first mix is smaller", 2, -5, -5},
		{"second mix is smaller", -5, 2, -5},
		{"equal mix ", -3, -3, -3},


		{"first negative is smaller", 2.0, 5.0, 2.0},
		{"second negative is smaller", 5.0, 2.0, 2.0},
		{"equal negatives ", 3.0, 3.0, 3.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := AnyMin(tt.a, tt.b); got != tt.want {
				t.Errorf("Min(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestBetween(t *testing.T) {
	tests := []struct {
		name     string
		a, b, c  int
		want     int
	}{
		{"under value", 1, 0, 5, 1},
		{"between value", 1, 3, 5, 3},
		{"over value", 1, 6, 5, 5},

		{"under value", 1.0, 0.0, 5.0, 1.0},
		{"between value", 1.0, 3.0, 5.0, 3.0},
		{"over value", 1.0, 6.0, 5.0, 5.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Between(tt.a, tt.b, tt.c); got != tt.want {
				t.Errorf("Between(%d, %d, %d) = %d, want %d", tt.a, tt.b, tt.c, got, tt.want)
			}
		})
	}
}
