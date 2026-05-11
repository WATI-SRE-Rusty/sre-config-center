package auth

import (
	"errors"

	"github.com/wati/config-center/apps/api/internal/authruntime"
	"github.com/wati/config-center/apps/api/internal/svc"
)

var ErrAuthRuntimeUnavailable = errors.New("auth runtime is unavailable")

func authRuntime(svcCtx *svc.ServiceContext) (*authruntime.Runtime, error) {
	if svcCtx == nil || svcCtx.Auth == nil {
		return nil, ErrAuthRuntimeUnavailable
	}
	return svcCtx.Auth, nil
}
