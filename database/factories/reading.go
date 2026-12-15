package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// StudyingSpanish gives a user Spanish as the language they study.
func StudyingSpanish(_ *factory.Faker, user *models.User) {
	user.StudyLanguage = new("es")
}

var Lesson = factory.New(func(fake *factory.Faker) models.Lesson {
	return models.Lesson{Language: "es", Title: fake.Sentence(), Kind: models.TextLesson, Status: models.LessonReady}
}).For("user", User.State(StudyingSpanish))

var Course = factory.New(func(fake *factory.Faker) models.Course {
	return models.Course{Language: "es", Title: fake.Sentence()}
}).For("user", User.State(StudyingSpanish))

var Term = factory.New(func(fake *factory.Faker) models.Term {
	return models.Term{Language: "es", Text: fake.Unique().Word(), Status: models.Learning, DueAt: new(fake.Now())}
})

func Owner(user models.User) func(*factory.Faker, *models.Term) {
	return func(_ *factory.Faker, term *models.Term) {
		term.UserID = user.ID
	}
}

func Text(text string) func(*factory.Faker, *models.Term) {
	return func(_ *factory.Faker, term *models.Term) {
		term.Text = text
	}
}

func Status(status models.TermStatus) func(*factory.Faker, *models.Term) {
	return func(_ *factory.Faker, term *models.Term) {
		term.Status = status
	}
}
