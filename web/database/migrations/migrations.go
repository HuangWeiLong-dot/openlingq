package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_15_000000_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_15_100000_add_study_language_to_users_table", Run: addStudyLanguageToUsersTable},
	{Name: "2026_12_15_100001_create_courses_table", Run: createCoursesTable},
	{Name: "2026_12_15_100002_create_lessons_table", Run: createLessonsTable},
	{Name: "2026_12_15_100003_create_sentences_table", Run: createSentencesTable},
	{Name: "2026_12_15_100004_create_terms_table", Run: createTermsTable},
	{Name: "2026_12_15_100005_create_reviews_table", Run: createReviewsTable},
	{Name: "2026_12_15_100006_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "2026_12_15_120000_add_stripe_customer_id_to_users_table", Run: addStripeCustomerIDToUsersTable},
	{Name: "2026_12_15_120001_create_subscriptions_table", Run: createSubscriptionsTable},
	{Name: "2026_12_15_130000_add_onboarding_dismissed_at_to_users_table", Run: addOnboardingDismissedAtToUsersTable},
	{Name: "2026_12_15_140000_dismiss_finished_onboarding", Run: dismissFinishedOnboarding},
	{Name: "2026_12_15_150000_add_discord_to_users_table", Run: addDiscordToUsersTable},
	{Name: "2026_12_15_160000_add_administration_to_users_table", Run: addAdministrationToUsersTable},
	{Name: "2026_12_15_160001_create_admin_events_table", Run: createAdminEventsTable},
	{Name: "2026_12_15_170000_create_mined_sentences_table", Run: createMinedSentencesTable},
}
