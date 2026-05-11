package authruntime

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/wati/config-center/apps/api/internal/domain/policy"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/types"
)

type Runtime struct {
	Config   Config
	Provider OIDCProvider
	Sessions *SessionManager
}

var ErrUserSuspended = errors.New("user is suspended")

type Actor struct {
	UserID string
	Email  string
	Role   string
	Status string
}

func (r *Runtime) Start(w http.ResponseWriter, req *http.Request) error {
	state, err := GenerateOpaqueToken()
	if err != nil {
		return err
	}

	http.SetCookie(w, r.stateCookie(state))
	http.Redirect(w, req, r.Provider.AuthCodeURL(state), http.StatusFound)
	return nil
}

func (r *Runtime) Callback(w http.ResponseWriter, req *http.Request) error {
	stateCookie, err := req.Cookie(r.stateCookieName())
	if err != nil {
		return fmt.Errorf("auth state cookie is required")
	}
	if req.URL.Query().Get("state") == "" || req.URL.Query().Get("state") != stateCookie.Value {
		return fmt.Errorf("auth state is invalid")
	}

	code := req.URL.Query().Get("code")
	if code == "" {
		return fmt.Errorf("auth code is required")
	}

	user, err := r.Provider.ExchangeAndVerify(req.Context(), code)
	if err != nil {
		return err
	}

	created, err := r.Sessions.BootstrapUserAndCreateSession(req.Context(), user, clientIP(req), req.UserAgent())
	if err != nil {
		return err
	}

	http.SetCookie(w, SessionCookie(r.Config.SessionCookieName, created.Token, created.ExpiresAt, r.Config.CookieSecure))
	http.SetCookie(w, ClearSessionCookie(r.stateCookieName(), r.Config.CookieSecure))
	http.Redirect(w, req, r.Config.AppRedirectURL, http.StatusFound)
	return nil
}

func (r *Runtime) GetSession(req *http.Request) (*types.SessionResponse, error) {
	_, row, err := r.lookupSessionFromCookie(req)
	if err != nil {
		return nil, err
	}

	response := sessionResponseFromRow(row)
	return &response, nil
}

func (r *Runtime) CurrentActor(req *http.Request) (Actor, error) {
	_, row, err := r.lookupSessionFromCookie(req)
	if err != nil {
		return Actor{}, err
	}
	return Actor{
		UserID: row.UserID,
		Email:  row.Email,
		Role:   row.Role,
		Status: row.Status,
	}, nil
}

func (r *Runtime) GetCSRF(req *http.Request) (*types.CsrfResponse, error) {
	token, row, err := r.lookupSessionFromCookie(req)
	if err != nil {
		return nil, err
	}

	return &types.CsrfResponse{Token: DeriveCSRFToken(token, row.CsrfSecretHash)}, nil
}

func (r *Runtime) Logout(w http.ResponseWriter, req *http.Request) error {
	cookie, err := req.Cookie(r.Config.SessionCookieName)
	if err == nil && cookie.Value != "" {
		if err := r.Sessions.RevokeSession(req.Context(), cookie.Value); err != nil {
			http.SetCookie(w, ClearSessionCookie(r.Config.SessionCookieName, r.Config.CookieSecure))
			return err
		}
	}

	http.SetCookie(w, ClearSessionCookie(r.Config.SessionCookieName, r.Config.CookieSecure))
	return nil
}

func (r *Runtime) lookupSessionFromCookie(req *http.Request) (string, db.GetActiveSessionByHashRow, error) {
	cookie, err := req.Cookie(r.Config.SessionCookieName)
	if err != nil || cookie.Value == "" {
		return "", db.GetActiveSessionByHashRow{}, fmt.Errorf("session cookie is required")
	}

	row, err := r.Sessions.LookupSession(req.Context(), cookie.Value)
	if err != nil {
		return "", db.GetActiveSessionByHashRow{}, err
	}
	if row.Status != "active" {
		return "", db.GetActiveSessionByHashRow{}, ErrUserSuspended
	}
	return cookie.Value, row, nil
}

func (r *Runtime) stateCookieName() string {
	return r.Config.SessionCookieName + "_state"
}

func (r *Runtime) stateCookie(value string) *http.Cookie {
	return &http.Cookie{
		Name:     r.stateCookieName(),
		Value:    value,
		Path:     "/",
		Expires:  time.Now().UTC().Add(10 * time.Minute),
		HttpOnly: true,
		Secure:   r.Config.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	}
}

func sessionResponseFromRow(row db.GetActiveSessionByHashRow) types.SessionResponse {
	summary := policy.SummaryForRole(policy.Role(row.Role))
	return types.SessionResponse{
		Authenticated: true,
		User: types.UserInfo{
			Id:          row.UserID,
			Email:       row.Email,
			DisplayName: row.DisplayName,
			AvatarUrl:   textValue(row.AvatarUrl),
			Role:        row.Role,
			Status:      row.Status,
			CreatedFrom: "google_sso",
		},
		PermissionsSummary: types.PermissionSummary{
			CanManageUsers:        summary.CanManageUsers,
			CanDirectApply:        summary.CanDirectApply,
			CanViewSecretDirectly: summary.CanViewSecretDirectly,
			CanApproveRequests:    summary.CanApproveRequests,
		},
		Session: types.SessionInfo{
			ExpiresAt:    timeValue(row.ExpiresAt).Format(time.RFC3339),
			CsrfRequired: true,
		},
	}
}

func clientIP(req *http.Request) string {
	host, _, err := net.SplitHostPort(req.RemoteAddr)
	if err == nil {
		return host
	}
	return req.RemoteAddr
}

func textValue(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func timeValue(value pgtype.Timestamptz) time.Time {
	if !value.Valid {
		return time.Time{}
	}
	return value.Time.UTC()
}
