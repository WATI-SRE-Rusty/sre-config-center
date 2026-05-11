package repository

import "testing"

func TestPostgresRepositoriesExposeBoundaries(t *testing.T) {
	repos := NewPostgresRepositoriesWithQuerier(nil)

	var _ Repositories = repos
	var _ AuthSessionRepository = repos.AuthSessions()
	var _ RegistryRepository = repos.Registry()
	var _ RequestRepository = repos.Requests()
	var _ SecretViewRepository = repos.SecretViews()
	var _ AuditRepository = repos.Audit()
	var _ VersionRepository = repos.Versions()
	var _ UserRepository = repos.Users()
}
