package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_19_000000_create_projects_table", Run: createProjectsTable},
	{Name: "2026_12_19_000001_create_api_keys_table", Run: createAPIKeysTable},
	{Name: "2026_12_19_000002_create_operations_table", Run: createOperationsTable},
	{Name: "2026_12_19_000003_create_comments_table", Run: createCommentsTable},
	{Name: "2026_12_19_000004_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_19_000005_create_invitations_table", Run: createInvitationsTable},
	{Name: "2026_12_20_000000_add_creator_and_last_use_to_api_keys_table", Run: addCreatorAndLastUseToAPIKeysTable},
}
