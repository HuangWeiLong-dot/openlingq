// Package lingqcollections answers LingQ's collection (course) API, so LingQ
// scripts can list and make the courses they import lessons into.
package lingqcollections

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/languages"
)

type NewCollection struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Collection is a course as LingQ lists it.
type Collection struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	LessonsCount int    `json:"lessonsCount"`
}

type page struct {
	Count    int          `json:"count"`
	Next     *string      `json:"next"`
	Previous *string      `json:"previous"`
	Results  []Collection `json:"results"`
}

// Index lists the user's courses in the language, all on one page.
func Index(r *web.Request) *web.Response {
	language, ok := languages.Find(r.PathValue("language"))
	if !ok {
		return web.JSON(page{Results: []Collection{}})
	}

	courses, err := model.Query[models.Course]().
		Scope(models.OwnedBy[models.Course](models.CurrentUser(r))).
		WhereEq("language", language.Code).
		WithCount("lessons").
		OrderBy("title").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	results := make([]Collection, len(courses))
	for i, course := range courses {
		results[i] = collection(course)
	}

	return web.JSON(page{Count: len(results), Results: results})
}

func Store(r *web.Request) *web.Response {
	language, ok := languages.Find(r.PathValue("language"))
	if !ok {
		return invalid(fmt.Sprintf("This server doesn't teach %q.", r.PathValue("language")))
	}

	form, err := r.Bind[NewCollection]()
	if err != nil {
		return web.Fail(err)
	}
	title := strings.TrimSpace(form.Title)
	if title == "" || len([]rune(title)) > 255 {
		return invalid("Give the course a title of at most 255 characters.")
	}

	course := models.Course{UserID: models.CurrentUser(r).ID, Language: language.Code, Title: title}
	if err := model.Create(r, &course); err != nil {
		return web.Fail(err)
	}

	return web.Created(collection(course))
}

func collection(course models.Course) Collection {
	c := Collection{ID: course.ID, Title: course.Title}
	if course.LessonsCount != nil {
		c.LessonsCount = *course.LessonsCount
	}

	return c
}

func invalid(detail string) *web.Response {
	return web.JSON(map[string]string{"detail": detail}).WithStatus(http.StatusBadRequest)
}
