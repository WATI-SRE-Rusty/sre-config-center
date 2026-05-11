package authruntime

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/domain/identity"
	"github.com/wati/config-center/apps/api/internal/repository"
	"github.com/wati/config-center/apps/api/internal/repository/db"
)

type SessionManager struct {
	Config Config
	Repo   repository.AuthSessionRepository
	Now    func() time.Time
	NewID  func(prefix string) string
}

type GoogleUser struct {
	Email       string
	DisplayName string
	AvatarURL   string
}

type CreatedSession struct {
	User      db.User
	Token     string
	ExpiresAt time.Time
}

func (m *SessionManager) BootstrapUserAndCreateSession(ctx context.Context, user GoogleUser, clientIP string, userAgent string) (CreatedSession, error) {
	email, err := identity.NormalizeEmail(user.Email)
	if err != nil {
		return CreatedSession{}, err
	}
	if !isAllowedConfiguredEmail(email, m.Config.AllowedDomain) {
		return CreatedSession{}, fmt.Errorf("email domain is not allowed")
	}

	now := m.now()
	dbUser, err := m.Repo.UpsertGoogleUser(ctx, db.UpsertGoogleUserParams{
		ID:           m.newID("usr"),
		Lower:        email,
		DisplayName:  user.DisplayName,
		AvatarUrl:    nullableText(user.AvatarURL),
		FirstLoginAt: timestamptz(now),
	})
	if err != nil {
		return CreatedSession{}, err
	}

	activeRoles, err := m.Repo.ListActiveRoleAssignmentsByUser(ctx, dbUser.ID)
	if err != nil {
		return CreatedSession{}, err
	}
	if len(activeRoles) == 0 {
		if _, err := m.Repo.CreateRoleAssignment(ctx, db.CreateRoleAssignmentParams{
			ID:              m.newID("ra"),
			UserID:          dbUser.ID,
			Role:            "dev",
			ScopeType:       "global",
			ServiceName:     pgtype.Text{},
			EnvironmentName: pgtype.Text{},
			GrantedBy:       pgtype.Text{},
			GrantedAt:       timestamptz(now),
		}); err != nil {
			return CreatedSession{}, err
		}
	}

	token, err := GenerateOpaqueToken()
	if err != nil {
		return CreatedSession{}, err
	}
	csrfSecret, err := GenerateOpaqueToken()
	if err != nil {
		return CreatedSession{}, err
	}

	expiresAt := now.Add(time.Duration(m.Config.SessionTTLHours) * time.Hour)
	if _, err := m.Repo.CreateSession(ctx, db.CreateSessionParams{
		ID:             m.newID("ses"),
		UserID:         dbUser.ID,
		SessionHash:    HashToken(token),
		CsrfSecretHash: HashToken(csrfSecret),
		IpAddress:      nullableText(clientIP),
		UserAgent:      nullableText(userAgent),
		CreatedAt:      timestamptz(now),
		ExpiresAt:      timestamptz(expiresAt),
	}); err != nil {
		return CreatedSession{}, err
	}

	return CreatedSession{User: dbUser, Token: token, ExpiresAt: expiresAt}, nil
}

func (m *SessionManager) LookupSession(ctx context.Context, token string) (db.GetActiveSessionByHashRow, error) {
	return m.Repo.GetActiveSessionByHash(ctx, db.GetActiveSessionByHashParams{
		SessionHash: HashToken(token),
		ExpiresAt:   timestamptz(m.now()),
	})
}

func (m *SessionManager) RevokeSession(ctx context.Context, token string) error {
	return m.Repo.RevokeSessionByHash(ctx, db.RevokeSessionByHashParams{
		SessionHash: HashToken(token),
		RevokedAt:   timestamptz(m.now()),
	})
}

func (m *SessionManager) now() time.Time {
	if m.Now != nil {
		return m.Now().UTC()
	}
	return time.Now().UTC()
}

func (m *SessionManager) newID(prefix string) string {
	if m.NewID != nil {
		return m.NewID(prefix)
	}
	token, err := GenerateOpaqueToken()
	if err != nil {
		return fmt.Sprintf("%s-%d", prefix, time.Now().UTC().UnixNano())
	}
	return prefix + "-" + token
}

func nullableText(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func timestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}

func isAllowedConfiguredEmail(email string, allowedDomain string) bool {
	domain := strings.ToLower(strings.TrimSpace(allowedDomain))
	if domain == "" || strings.Count(email, "@") != 1 {
		return false
	}
	_, emailDomain, ok := strings.Cut(email, "@")
	return ok && emailDomain == domain
}
