package auth

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/svc"
)

var ErrAuthRuntimeUnavailable = errors.New("auth runtime is unavailable")
var ErrUnauthenticated = errors.New("unauthenticated")

func authRuntime(svcCtx *svc.ServiceContext) (*authruntime.Runtime, error) {
	if svcCtx == nil || svcCtx.Auth == nil {
		return nil, ErrAuthRuntimeUnavailable
	}
	return svcCtx.Auth, nil
}

func mapSessionError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) || strings.Contains(err.Error(), "session cookie is required") {
		return fmt.Errorf("%w: %v", ErrUnauthenticated, err)
	}
	return err
}
