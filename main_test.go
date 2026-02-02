package main

import (
	"testing"
	"time"
)

func Test_nextSchedule(t *testing.T) {
	type args struct {
		now    time.Time
		month  int
		day    int
		hour   int
		minute int
	}

	tests := []struct {
		name    string
		args    args
		want    time.Time
		wantErr bool
	}{
		{
			name: "wildcard all fields",
			args: args{
				now:    time.Date(2026, 2, 2, 10, 30, 0, 0, time.UTC),
				month:  -1,
				day:    -1,
				hour:   -1,
				minute: -1,
			},
			want:    time.Date(2026, 2, 2, 10, 31, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name: "fixed minute only",
			args: args{
				now:    time.Date(2026, 2, 2, 10, 15, 0, 0, time.UTC),
				month:  -1,
				day:    -1,
				hour:   -1,
				minute: 45,
			},
			want:    time.Date(2026, 2, 2, 10, 45, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name: "minute already passed this hour",
			args: args{
				now:    time.Date(2026, 2, 2, 10, 50, 0, 0, time.UTC),
				month:  -1,
				day:    -1,
				hour:   -1,
				minute: 30,
			},
			want:    time.Date(2026, 2, 2, 11, 30, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name: "daily at specific time",
			args: args{
				now:    time.Date(2026, 2, 2, 8, 0, 0, 0, time.UTC),
				month:  -1,
				day:    -1,
				hour:   14,
				minute: 30,
			},
			want:    time.Date(2026, 2, 2, 14, 30, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name: "time already passed today",
			args: args{
				now:    time.Date(2026, 2, 2, 16, 0, 0, 0, time.UTC),
				month:  -1,
				day:    -1,
				hour:   14,
				minute: 30,
			},
			want:    time.Date(2026, 2, 3, 14, 30, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name: "monthly on 15th",
			args: args{
				now:    time.Date(2026, 2, 5, 10, 0, 0, 0, time.UTC),
				month:  -1,
				day:    15,
				hour:   -1,
				minute: -1,
			},
			want:    time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name: "15th already passed this month",
			args: args{
				now:    time.Date(2026, 2, 20, 10, 0, 0, 0, time.UTC),
				month:  -1,
				day:    15,
				hour:   -1,
				minute: -1,
			},
			want:    time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name: "specific month and day",
			args: args{
				now:    time.Date(2026, 1, 10, 10, 0, 0, 0, time.UTC),
				month:  3,
				day:    25,
				hour:   -1,
				minute: -1,
			},
			want:    time.Date(2026, 3, 25, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name: "date already passed this year",
			args: args{
				now:    time.Date(2026, 4, 10, 10, 0, 0, 0, time.UTC),
				month:  3,
				day:    15,
				hour:   -1,
				minute: -1,
			},
			want:    time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name: "full cron specification",
			args: args{
				now:    time.Date(2026, 1, 10, 8, 0, 0, 0, time.UTC),
				month:  6,
				day:    15,
				hour:   9,
				minute: 30,
			},
			want:    time.Date(2026, 6, 15, 9, 30, 0, 0, time.UTC),
			wantErr: false,
		},

		// ---------- INVALID INPUT CASES ----------

		{
			name: "feb 30 does not exist",
			args: args{
				now:    time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
				month:  2,
				day:    30,
				hour:   -1,
				minute: -1,
			},
			want:    time.Time{},
			wantErr: true,
		},
		{
			name: "31st in april does not exist",
			args: args{
				now:    time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
				month:  4,
				day:    31,
				hour:   -1,
				minute: -1,
			},
			want:    time.Time{},
			wantErr: true,
		},
		{
			name: "leap year feb 29 valid",
			args: args{
				now:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				month:  2,
				day:    29,
				hour:   -1,
				minute: -1,
			},
			want:    time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
		{
			name: "end of year rollover",
			args: args{
				now:    time.Date(2026, 12, 31, 23, 59, 0, 0, time.UTC),
				month:  -1,
				day:    -1,
				hour:   -1,
				minute: -1,
			},
			want:    time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := nextSchedule(
				tt.args.now,
				tt.args.month,
				tt.args.day,
				tt.args.hour,
				tt.args.minute,
			)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !got.Equal(tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
