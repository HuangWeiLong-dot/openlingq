package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/hash"

	"app/actions"
	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

// database creates a local account, test@example.com with the password
// "password", studying Spanish, with a lesson to read.
func database(ctx context.Context) error {
	password, err := hash.Make(ctx, "password")
	if err != nil {
		return err
	}

	user, err := factories.User.State(factories.StudyingSpanish).Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
		user.Password = &password
	})
	if err != nil {
		return err
	}

	lesson := models.Lesson{UserID: user.ID, Language: "es", Title: "El zorro y las uvas"}

	return actions.CreateLesson(ctx, &lesson, []string{
		"Una tarde de verano, un zorro hambriento caminaba por el campo. De repente, vio unas uvas moradas que colgaban de una parra muy alta.",
		"El zorro saltó una vez, y otra, y otra más, pero nunca llegó a tocarlas. Cansado, se sentó a la sombra y miró las uvas con rabia.",
		"«No importa», dijo al fin mientras se alejaba. «Seguro que estaban verdes.» Es fácil despreciar lo que no se puede conseguir.",
	})
}
