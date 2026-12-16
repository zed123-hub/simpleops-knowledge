package schedule

import (
	"testing"
	"time"
)

func tokyo(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// 定时规则：每天、每周、每月几号（小月按月底）、每月第几个工作日、每隔几小时，以及不合法的规则。
func TestScheduleNext(t *testing.T) {
	loc := tokyo(t)
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, loc)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	cases := []struct {
		name  string
		s     Schedule
		after string
		want  []string
		text  string
	}{
		{"每天", Schedule{Every: EveryDay, Time: "09:00"}, "2026-12-10 08:59", []string{"2026-12-10 09:00", "2026-12-11 09:00"}, "每天 09:00"},
		{"每天已过点", Schedule{Every: EveryDay, Time: "09:00"}, "2026-12-10 09:00", []string{"2026-12-11 09:00"}, "每天 09:00"},
		{"每周一三", Schedule{Every: EveryWeek, Time: "08:30", Weekdays: []int{3, 1, 3}}, "2026-12-10 10:00",
			[]string{"2026-12-14 08:30", "2026-12-16 08:30", "2026-12-21 08:30"}, "每周周一、周三 08:30"},
		{"工作日", Schedule{Every: EveryWeek, Time: "08:30", Weekdays: []int{1, 2, 3, 4, 5}}, "2026-12-11 09:00",
			[]string{"2026-12-14 08:30"}, "每个工作日（周一到周五） 08:30"},
		{"每月31号", Schedule{Every: EveryMonthDay, Time: "07:00", Day: 31}, "2027-01-31 08:00",
			[]string{"2027-02-28 07:00", "2027-03-31 07:00"}, "每月 31 号 07:00"},
		// 2027-01-01 是周五，第 1 个工作日就是 1 号；2027-05-01 是周六，第 1 个工作日是 5 月 3 日（周一）
		{"每月第1个工作日", Schedule{Every: EveryMonthWorkday, Time: "09:00", Day: 1}, "2026-12-10 10:00",
			[]string{"2027-01-01 09:00", "2027-02-01 09:00"}, "每月第 1 个工作日 09:00"},
		{"五月第1个工作日", Schedule{Every: EveryMonthWorkday, Time: "09:00", Day: 1}, "2027-04-02 10:00",
			[]string{"2027-05-03 09:00"}, "每月第 1 个工作日 09:00"},
		{"每6小时", Schedule{Every: EveryHours, Hours: 6, Time: "00:15"}, "2026-12-10 13:00",
			[]string{"2026-12-10 18:15", "2026-12-11 00:15", "2026-12-11 06:15"}, "每 6 小时（00:15 起）"},
	}
	for _, c := range cases {
		s := c.s
		if err := s.Validate(); err != nil {
			t.Fatalf("%s：规则应合法：%v", c.name, err)
		}
		got := s.NextN(at(c.after), loc, len(c.want))
		for i, w := range c.want {
			if i >= len(got) || !got[i].Equal(at(w)) {
				t.Errorf("%s：第 %d 次应为 %s，实际 %v", c.name, i+1, w, got)
				break
			}
		}
		if s.Describe() != c.text {
			t.Errorf("%s：说法应为 %q，实际 %q", c.name, c.text, s.Describe())
		}
	}
	bad := []Schedule{
		{Every: EveryDay, Time: "25:00"}, {Every: EveryWeek, Time: "09:00"}, {Every: EveryMonthDay, Time: "09:00", Day: 32},
		{Every: EveryMonthWorkday, Time: "09:00", Day: 0}, {Every: EveryHours, Time: "00:00", Hours: 5}, {Every: "minute", Time: "09:00"},
	}
	for _, b := range bad {
		if err := b.Validate(); err == nil {
			t.Errorf("规则 %+v 应该不合法", b)
		}
	}
}
