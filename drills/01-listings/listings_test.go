package listings

import (
	"errors"
	"slices"
	"strconv"
	"testing"
)

func TestParsePrice(t *testing.T) {
	tests := []struct {
		name    string
		input   []string
		want    []int
		wantErr bool
	}{
		{name: "empty state", input: []string{}, want: nil, wantErr: false},
		{name: "price 150", input: []string{"100", "150"}, want: []int{100, 150}, wantErr: false},
		{name: "garbage middle", input: []string{"10", "abc", "30"}, want: nil, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParsePrice(tc.input)
			if tc.wantErr {
				var numErr *strconv.NumError
				if !errors.As(err, &numErr) {
					t.Fatalf("ждал *strconv.NumError, got %T (err=%v)", err, err)
				}
				return // ошибка правильного типа — дальше не сравниваем
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
