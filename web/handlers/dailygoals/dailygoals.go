// Package dailygoals is the XP a day the user aims for, and their streak.
package dailygoals

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

type Goal struct {
	DailyGoal int64  `json:"daily_goal"`
	TimeZone  string `json:"time_zone"`
}

func (f *Goal) Rules(r *web.Request) (validation.Rules, error) {
	t := i18n.T(r)

	return validation.For(f,
		rule.Field(&f.DailyGoal, rule.Required.Message(t.GuidedGoalInvalid), rule.In(actions.DailyGoals...).Message(t.GuidedGoalInvalid)),
		rule.Field(&f.TimeZone, rule.Max(64)),
	), nil
}

// Show is the user's streak, today's XP and the last week.
func Show(r *web.Request) *web.Response {
	stats, err := actions.StudyStatsOf(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(stats)
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[Goal]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetTimeZone(r, user, form.TimeZone); err != nil {
		return web.Fail(err)
	}
	if err := actions.SetDailyGoal(r, user, form.DailyGoal); err != nil {
		return web.Fail(err)
	}

	if !r.WantsJSON() {
		return web.Back()
	}
	stats, err := actions.StudyStatsOf(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(stats)
}
