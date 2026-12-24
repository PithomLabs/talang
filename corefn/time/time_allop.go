package time

import "github.com/PithomLabs/talang/interpreter"

func AllOperations() []interpreter.TaFunction {
	return []interpreter.TaFunction{
		After,
		Before,
		BetweenTimes,
		ParseTime,
		Hour,
		Minute,
		Date,
		Month,
		MonthDay,
		WeekDay,
		Year,
		FormatTime,
		MatchTime,
		Days,
		AddDuration,
		SubDuration,
		DaysBetween,
	}
}
