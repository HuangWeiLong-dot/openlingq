package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// XP the app gives. Every kind of study counts towards the daily goal and the
// streak: guided lessons, flashcard reviews and finished reading lessons.
const (
	LessonXP       = 10
	PerfectBonusXP = 5
	TestPassedXP   = 20
	TestTriedXP    = 5
	ReviewXP       = 1
	ReadingXP      = 10
)

// Streak freezes: one comes with every week of streak, up to MaxFreezes, and
// each covers one missed day by itself.
const (
	MaxFreezes        = 2
	FreezeEveryNDays  = 7
	DefaultDailyGoal  = 20
	DaysInStudyRecord = 7
)

// DailyGoals are the goals people can choose, in XP a day.
var DailyGoals = []int64{10, 20, 30, 50}

// StudyStats is a user's streak and today's progress towards their goal.
type StudyStats struct {
	Streak       int             `json:"streak"`
	Longest      int             `json:"longest"`
	Freezes      int64           `json:"freezes"`
	StudiedToday bool            `json:"studied_today"`
	TodayXP      int64           `json:"today_xp"`
	DailyGoal    int64           `json:"daily_goal"`
	GoalMet      bool            `json:"goal_met"`
	TotalXP      int64           `json:"total_xp"`
	Week         []StudyDayStats `json:"week"`
}

// StudyDayStats is one of the last seven days.
type StudyDayStats struct {
	Day     string `json:"day"`
	XP      int64  `json:"xp"`
	Frozen  bool   `json:"frozen"`
	GoalMet bool   `json:"goal_met"`
}

// UserLocation is the user's time zone, which decides when their day starts.
func UserLocation(user *models.User) *time.Location {
	if user.TimeZone != nil {
		if location, err := time.LoadLocation(*user.TimeZone); err == nil {
			return location
		}
	}

	return time.UTC
}

// SetTimeZone remembers the time zone a device reports, when it is a real one.
func SetTimeZone(ctx context.Context, user *models.User, zone string) error {
	if zone == "" || (user.TimeZone != nil && *user.TimeZone == zone) {
		return nil
	}
	if _, err := time.LoadLocation(zone); err != nil {
		return nil
	}

	return model.Update(ctx, user, db.Values{"time_zone": zone})
}

// MaxOfflineDays is how many days back a lesson finished offline and sent
// later still counts on the day it was finished.
const MaxOfflineDays = 3

// clockSkew is how far ahead of the server a device's clock may be.
const clockSkew = 5 * time.Minute

// StudyDayAt is the user's day that XP earned at a moment counts on: the day
// of that moment, in the user's time zone, for a lesson finished offline and
// sent later. A moment in the future, more than MaxOfflineDays days back, or
// before a day that already has XP counts today instead, so a late sync never
// changes a day the streak has moved past.
func StudyDayAt(ctx context.Context, user *models.User, at *time.Time) (date.Date, error) {
	location := UserLocation(user)
	today := date.TodayIn(ctx, location)
	if at == nil || at.After(date.Now(ctx).Add(clockSkew)) {
		return today, nil
	}
	day := date.Of(at.In(location))
	if day.After(today) {
		return today, nil
	}
	if day.DaysUntil(today) > MaxOfflineDays {
		return today, nil
	}
	later, err := model.Query[models.StudyDay]().WhereEq("user_id", user.ID).WhereGt("day", day).Count(ctx)
	if err != nil || later > 0 {
		return today, err
	}

	return day, nil
}

// AwardXP adds XP to the user's day. The first XP of a day extends the streak:
// missed days since the last one are covered by freezes when there are enough,
// and every week of streak earns a freeze.
func AwardXP(ctx context.Context, user *models.User, xp, lessons int64) error {
	return AwardXPOn(ctx, user, xp, lessons, date.TodayIn(ctx, UserLocation(user)))
}

// AwardXPOn adds XP to one of the user's days, as AwardXP does to today. The
// day comes from StudyDayAt, so no day after it has XP yet.
func AwardXPOn(ctx context.Context, user *models.User, xp, lessons int64, today date.Date) error {
	if xp <= 0 {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.StudyDay]().WhereEq("user_id", user.ID).WhereEq("day", today).First(ctx)
		if err == nil {
			return model.Update(ctx, &existing, db.Values{"xp": existing.XP + xp, "lessons": existing.Lessons + lessons, "frozen": false})
		}
		if !db.IsNotFound(err) {
			return err
		}

		freezes := user.StreakFreezes
		last, err := model.Query[models.StudyDay]().WhereEq("user_id", user.ID).WhereLt("day", today).OrderByDesc("day").First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if err == nil {
			missed := int64(last.Day.DaysUntil(today) - 1)
			if missed > 0 && missed <= freezes {
				for i := int64(1); i <= missed; i++ {
					frozen := models.StudyDay{UserID: user.ID, Day: last.Day.AddDays(int(i)), Frozen: true}
					if err := model.Create(ctx, &frozen); err != nil {
						return err
					}
				}
				freezes -= missed
			}
		}

		day := models.StudyDay{UserID: user.ID, Day: today, XP: xp, Lessons: lessons}
		if err := model.Create(ctx, &day); err != nil {
			return err
		}

		days, err := studyDays(ctx, user)
		if err != nil {
			return err
		}
		if streak, _ := streakAt(days, today, 0); streak > 0 && streak%FreezeEveryNDays == 0 && freezes < MaxFreezes {
			freezes++
		}
		if freezes != user.StreakFreezes {
			return model.Update(ctx, user, db.Values{"streak_freezes": freezes})
		}

		return nil
	})
}

// StudyStatsOf reads the user's streak, goal and last week.
func StudyStatsOf(ctx context.Context, user *models.User) (StudyStats, error) {
	days, err := studyDays(ctx, user)
	if err != nil {
		return StudyStats{}, err
	}
	today := date.TodayIn(ctx, UserLocation(user))
	goal := user.DailyGoal
	if goal == 0 {
		goal = DefaultDailyGoal
	}

	stats := StudyStats{Freezes: user.StreakFreezes, DailyGoal: goal, Week: []StudyDayStats{}}
	byDay := map[date.Date]models.StudyDay{}
	for _, day := range days {
		byDay[day.Day] = day
		stats.TotalXP += day.XP
	}
	if day, ok := byDay[today]; ok && !day.Frozen {
		stats.StudiedToday = true
		stats.TodayXP = day.XP
	}
	stats.GoalMet = stats.TodayXP >= goal
	stats.Streak, _ = streakAt(days, today, user.StreakFreezes)
	stats.Longest = longestStreak(days)

	for i := DaysInStudyRecord - 1; i >= 0; i-- {
		d := today.AddDays(-i)
		day := byDay[d]
		stats.Week = append(stats.Week, StudyDayStats{Day: d.String(), XP: day.XP, Frozen: day.Frozen, GoalMet: day.XP >= goal})
	}

	return stats, nil
}

// SetDailyGoal changes the XP a day the user aims for.
func SetDailyGoal(ctx context.Context, user *models.User, goal int64) error {
	return model.Update(ctx, user, db.Values{"daily_goal": goal})
}

func studyDays(ctx context.Context, user *models.User) ([]models.StudyDay, error) {
	return model.Query[models.StudyDay]().WhereEq("user_id", user.ID).OrderBy("day").Get(ctx)
}

// streakAt counts the days studied in a row up to today. A day not studied yet
// today doesn't break it, and missed days that freezes left in hand would
// cover don't either; frozen days keep a streak without adding to it.
func streakAt(days []models.StudyDay, today date.Date, freezesLeft int64) (int, bool) {
	has := map[date.Date]models.StudyDay{}
	for _, day := range days {
		has[day.Day] = day
	}

	cursor := today
	if _, ok := has[cursor]; !ok {
		cursor = cursor.AddDays(-1)
	}
	for gap := int64(0); ; gap++ {
		if _, ok := has[cursor]; ok {
			break
		}
		if gap >= freezesLeft {
			return 0, false
		}
		cursor = cursor.AddDays(-1)
	}

	streak := 0
	for {
		day, ok := has[cursor]
		if !ok {
			break
		}
		if !day.Frozen {
			streak++
		}
		cursor = cursor.AddDays(-1)
	}

	return streak, true
}

// longestStreak reads days in date order.
func longestStreak(days []models.StudyDay) int {
	longest, run := 0, 0
	for i, day := range days {
		if i > 0 && days[i-1].Day.DaysUntil(day.Day) != 1 {
			run = 0
		}
		if !day.Frozen {
			run++
		}
		longest = max(longest, run)
	}

	return longest
}
