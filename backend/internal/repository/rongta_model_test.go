package repository

import (
	"testing"
)

func Test_getQuarter(t *testing.T) {
	type args struct {
		month int
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "should return I quarter",
			args: args{month: 1},
			want: "I",
		},
		{
			name: "should return I quarter",
			args: args{month: 2},
			want: "I",
		},
		{
			name: "should return I quarter",
			args: args{month: 3},
			want: "I",
		},
		{
			name: "should return II quarter",
			args: args{month: 4},
			want: "II",
		},
		{
			name: "should return II quarter",
			args: args{month: 5},
			want: "II",
		},
		{
			name: "should return II quarter",
			args: args{month: 6},
			want: "II",
		},
		{
			name: "should return III quarter",
			args: args{month: 7},
			want: "III",
		},
		{
			name: "should return III quarter",
			args: args{month: 8},
			want: "III",
		},
		{
			name: "should return III quarter",
			args: args{month: 9},
			want: "III",
		},
		{
			name: "should return IV quarter",
			args: args{month: 10},
			want: "IV",
		},
		{
			name: "should return IV quarter",
			args: args{month: 11},
			want: "IV",
		},
		{
			name: "should return IV quarter",
			args: args{month: 12},
			want: "IV",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getQuarter(tt.args.month); got != tt.want {
				t.Errorf("getQuarter() = %v, want %v", got, tt.want)
			}
		})
	}
}
