package time_test

import (
	"testing"
	"time"

	"github.com/araddon/dateparse"
	"github.com/vjeantet/jodaTime"

	helpers "github.com/PithomLabs/talang/testhelpers"
	"github.com/PithomLabs/talang/token"
)

func TestAfter(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `after 2006-01-02T19:04:05Z 2006-01-02T15:04:05Z`, Binding: nil, Expected: token.NewBool(true)}, helpers.Test{Input: `after 2006-01-01T19:04:05Z 2006-01-02T15:04:05Z`, Binding: nil, Expected: token.NewBool(false)})
}

func TestBefore(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `before 2006-01-02T19:04:05Z 2006-01-02T15:04:05Z`, Binding: nil, Expected: token.NewBool(false)}, helpers.Test{Input: `before 2006-01-01T19:04:05Z 2006-01-02T15:04:05Z`, Binding: nil, Expected: token.NewBool(true)})
}

func TestBetweenTimes(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `betweenTimes 2006-01-02T19:04:05Z 2006-01-01T15:04:05Z 2006-01-03T19:04:05Z`, Binding: nil, Expected: token.NewBool(true)}, helpers.Test{Input: `betweenTimes 2006-01-01T19:04:05Z 2006-01-02T15:04:05Z 2006-01-03T19:04:05Z`, Binding: nil, Expected: token.NewBool(false)})
}

func TestParseTime(t *testing.T) {
	_time, _ := dateparse.ParseAny("2018-01-02T19:04:05Z")
	helpers.RunTests(t, helpers.Test{Input: `parseTime "2018-01-02T19:04:05Z"`, Binding: nil, Expected: token.NewTime(_time)}, helpers.Test{Input: `parseTime "2018-01-02T19:04:05Z"`, Binding: nil, Expected: token.NewTime(_time)}, helpers.Test{Input: `parseTime "-42"`, Binding: nil, Expected: helpers.Error{}}, helpers.Test{Input: `parseTime 10:30:31 HH:mm:ss`, Binding: nil, Expected: token.NewTime(mustParseJodaTime("HH:mm:ss", "10:30:31"))}, helpers.Test{Input: `parseTime 10:30:31 OO:TT:{{`, Binding: nil, Expected: helpers.Error{}})
}

func mustParseJodaTime(layout string, date string) time.Time {
	time, err := jodaTime.Parse(layout, date)
	if err != nil {
		panic(err)
	}
	return time
}

func TestDate(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `date 2018-01-02T19:04:05Z`, Binding: nil, Expected: token.NewString("2018-01-02")})
}

func TestMonth(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `month 2018-01-02T19:04:05Z`, Binding: nil, Expected: token.NewString("1")})
}

func TestYear(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `year 2018-01-02T19:04:05Z`, Binding: nil, Expected: token.NewString("2018")})
}

func TestMonthDay(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `monthDay 2018-01-14T19:04:05Z`, Binding: nil, Expected: token.NewString("14")})
}
func TestWeekDay(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `weekDay 2018-03-11T19:04:05Z`, Binding: nil, Expected: token.NewString("0")})
}

func TestFormatTime(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `formatTime 2018-03-11T19:04:05Z`, Binding: nil, Expected: token.NewString("2018-03-11T19:04:05Z")})
}

func TestHour(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `hour 2018-03-11T00:04:05Z`, Binding: nil, Expected: token.NewString("0")}, helpers.Test{Input: `hour 2018-03-11T23:04:05Z`, Binding: nil, Expected: token.NewString("23")}, helpers.Test{Input: `hour 2018-03-11T04:04:05Z`, Binding: nil, Expected: token.NewString("4")})
}

func TestMinute(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `minute 2018-03-11T00:04:05Z`, Binding: nil, Expected: token.NewString("4")}, helpers.Test{Input: `minute 2018-03-11T00:52:05Z`, Binding: nil, Expected: token.NewString("52")})
}

func TestMatchTime(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `matchTime 2018-03-11T00:04:05Z 2018-03-11T00:04:05Z YYYY-MM-DD`, Binding: nil, Expected: token.NewBool(true)}, helpers.Test{Input: `matchTime 2018-04-11T00:04:05Z 2018-03-11T00:04:05Z YYYY-MM-DD`, Binding: nil, Expected: token.NewBool(false)})
}

func TestAddDuration(t *testing.T) {
	_time1, _ := time.Parse(time.RFC3339, "2018-03-11T00:05:05Z")
	_time2, _ := time.Parse(time.RFC3339, "2018-03-12T02:04:05Z")
	_time3, _ := time.Parse(time.RFC3339, "2018-03-19T02:04:05Z")
	helpers.RunTests(t, helpers.Test{Input: `addDuration 2018-03-11T00:04:05Z 1 "minutes"`, Binding: nil, Expected: token.NewTime(_time1)}, helpers.Test{Input: `addDuration 2018-03-12T00:04:05Z 2 "hours"`, Binding: nil, Expected: token.NewTime(_time2)}, helpers.Test{Input: `addDuration 2018-03-14T02:04:05Z 5 "days"`, Binding: nil, Expected: token.NewTime(_time3)}, helpers.Test{Input: `addDuration 2018-03-14T02:04:05Z 5 "eons"`, Binding: nil, Expected: helpers.Error{}})
}

func TestSubDuration(t *testing.T) {
	_time1, _ := time.Parse(time.RFC3339, "2018-03-11T00:03:05Z")
	helpers.RunTests(t, helpers.Test{Input: `subDuration 2018-03-11T00:04:05Z 1 "minutes"`, Binding: nil, Expected: token.NewTime(_time1)}, helpers.Test{Input: `subDuration 2018-03-14T02:04:05Z 5 "eons"`, Binding: nil, Expected: helpers.Error{}})
}

func TestDaysBetween(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `daysBetween 2006-01-02T19:04:05Z 2006-01-02T22:19:05Z`, Binding: nil, Expected: token.NewDecimalFromFloat(0.13541666666666666)})
}
