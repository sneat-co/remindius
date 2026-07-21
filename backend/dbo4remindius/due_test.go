package dbo4remindius

import (
	"testing"
	"time"
)

func TestDueSpecIsEmpty(t *testing.T) {
	tests := []struct {
		name string
		due  *DueSpec
		want bool
	}{
		{name: "nil", want: true},
		{name: "zero", due: &DueSpec{}, want: true},
		{name: "date", due: &DueSpec{Date: "2026-07-21"}},
		{name: "time", due: &DueSpec{Time: "12:30"}},
		{name: "happening", due: &DueSpec{HappeningID: "h1"}},
		{name: "text", due: &DueSpec{Text: "tomorrow"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.due.IsEmpty(); got != tt.want {
				t.Fatalf("IsEmpty() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDueSpecIsPastDate(t *testing.T) {
	now := time.Date(2026, time.July, 21, 15, 30, 0, 0, time.FixedZone("test", 3600))
	tests := []struct {
		name string
		due  *DueSpec
		want bool
	}{
		{name: "nil"},
		{name: "no date", due: &DueSpec{Text: "later"}},
		{name: "invalid", due: &DueSpec{Date: "not-a-date"}},
		{name: "past", due: &DueSpec{Date: "2026-07-20"}, want: true},
		{name: "today", due: &DueSpec{Date: "2026-07-21"}},
		{name: "future", due: &DueSpec{Date: "2026-07-22"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.due.IsPastDate(now); got != tt.want {
				t.Fatalf("IsPastDate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDueSpecValidate(t *testing.T) {
	tests := []struct {
		name    string
		due     *DueSpec
		wantErr bool
	}{
		{name: "nil"},
		{name: "empty", due: &DueSpec{}},
		{name: "valid date and time", due: &DueSpec{Date: "2026-07-21", Time: "12:30"}},
		{name: "text only", due: &DueSpec{Text: "Friday morning"}},
		{name: "invalid date", due: &DueSpec{Date: "21-07-2026"}, wantErr: true},
		{name: "invalid time", due: &DueSpec{Time: "30:00"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.due.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
