// Package guidedcourses is the guided courses' picker and each course's path.
package guidedcourses

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/i18n"
	"app/models"
)

type Catalogue struct {
	Courses []actions.CourseSummary `json:"courses"`
	Stats   actions.StudyStats      `json:"stats"`
	Goals   []int64                 `json:"goals"`
}

// Index lists the courses, with the user's streak and daily goal.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	courses, err := actions.GuidedCourses(r, user, string(i18n.FromRequest(r)))
	if err != nil {
		return web.Fail(err)
	}
	stats, err := actions.StudyStatsOf(r, user)
	if err != nil {
		return web.Fail(err)
	}

	catalogue := Catalogue{Courses: courses, Stats: stats, Goals: actions.DailyGoals}
	if r.WantsJSON() {
		return web.JSON(catalogue)
	}

	return inertia.Render("Guided/Index", inertia.Props{"courses": catalogue.Courses, "stats": stats, "goals": catalogue.Goals})
}

type CoursePath struct {
	actions.Path
	Stats actions.StudyStats `json:"stats"`
}

// Show is a course's path: its units and lessons, what is done and what's next.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	course, err := actions.FindGuidedCourse(r, r.PathValue("course"))
	if err != nil {
		return web.Fail(err)
	}
	path, err := actions.CoursePath(r, user, course, string(i18n.FromRequest(r)))
	if err != nil {
		return web.Fail(err)
	}
	stats, err := actions.StudyStatsOf(r, user)
	if err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() {
		return web.JSON(CoursePath{Path: path, Stats: stats})
	}

	return inertia.Render("Guided/Show", inertia.Props{"path": path, "stats": stats})
}
