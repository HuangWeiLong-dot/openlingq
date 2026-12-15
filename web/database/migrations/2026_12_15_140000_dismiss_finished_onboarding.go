package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
)

// dismissFinishedOnboarding puts the guide away for readers who had done
// every step before it shipped, so they aren't greeted by "You're all set".
// The conditions are onboarding.For's five steps, copied rather than called
// so later changes to the guide don't rewrite history. Migrations run
// without the application's clock, so the time is time.Now's.
func dismissFinishedOnboarding(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		update users set onboarding_dismissed_at = ?
		where onboarding_dismissed_at is null
			and study_language is not null
			and exists(select 1 from lessons where user_id = users.id and language = users.study_language)
			and exists(select 1 from terms where user_id = users.id and language = users.study_language and status = 'learning')
			and (select count(*) from terms where user_id = users.id and language = users.study_language
				and status = 'known' and lemma_id is null) >= 10
			and exists(select 1 from reviews where user_id = users.id)`,
		time.Now(),
	)

	return err
}
