// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package registry

import (
	"context"
	"net/http"

	"github.com/wati/config-center/apps/api/internal/adapter"
	"github.com/wati/config-center/apps/api/internal/repository/db"
	"github.com/wati/config-center/apps/api/internal/svc"
	"github.com/wati/config-center/apps/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetFragmentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetFragmentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFragmentLogic {
	return &GetFragmentLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetFragmentLogic) GetFragment(r *http.Request, req *types.FragmentPath) (resp *types.FragmentReadResponse, err error) {
	actor, err := currentActor(l.svcCtx, r)
	if err != nil {
		return nil, err
	}
	registryRepo, usersRepo, err := registryRepositories(l.svcCtx)
	if err != nil {
		return nil, err
	}
	service, err := registryRepo.GetActiveServiceByName(l.ctx, req.ServiceName)
	if err != nil {
		return nil, mapRegistryError(err)
	}
	environment, err := registryRepo.GetActiveEnvironmentByName(l.ctx, db.GetActiveEnvironmentByNameParams{
		ServiceID: service.ID,
		Name:      req.EnvironmentName,
	})
	if err != nil {
		return nil, mapRegistryError(err)
	}
	assignments, err := usersRepo.ListActiveRoleAssignmentsForUser(l.ctx, actor.UserID)
	if err != nil {
		return nil, ErrRepositoryUnavailable
	}
	if !hasScopeAccess(assignments, service, environment) {
		return nil, ErrPermissionDenied
	}
	source, err := registryRepo.GetActiveSourceByID(l.ctx, req.SourceId)
	if err != nil {
		return nil, mapRegistryError(err)
	}
	if source.ServiceID != service.ID || source.EnvironmentID != environment.ID {
		return nil, ErrNotFound
	}
	fragment, err := registryRepo.GetFragmentByID(l.ctx, req.FragmentId)
	if err != nil {
		return nil, mapRegistryError(err)
	}
	if fragment.SourceID != source.ID {
		return nil, ErrNotFound
	}
	if l.svcCtx == nil || l.svcCtx.SourceReaders == nil {
		return nil, ErrSourceUnavailable
	}
	nativeRef, err := decodeObject(source.NativeRef)
	if err != nil {
		return nil, ErrSourceUnavailable
	}
	selector, err := decodeObject(fragment.Selector)
	if err != nil {
		return nil, ErrSourceUnavailable
	}
	result, err := l.svcCtx.SourceReaders.Read(l.ctx, adapter.SourceRef{
		ID:        source.ID,
		Type:      source.SourceType,
		NativeRef: nativeRef,
	}, adapter.FragmentRef{
		ID:       fragment.ID,
		Key:      fragment.FragmentKey,
		Selector: selector,
	})
	if err != nil {
		return nil, mapSourceReadError(err)
	}
	actions := fragmentActions(fragment)

	return &types.FragmentReadResponse{
		Service:     mapService(service),
		Environment: mapEnvironment(environment, 0),
		Source:      mapSource(source, 1),
		Fragment:    mapFragment(fragment),
		Version: types.FragmentVersionInfo{
			SourceVersionId: textValue(source.CurrentVersionID),
			NativeRevision:  result.NativeRevision,
		},
		Content: mapContent(result),
		Actions: actions,
	}, nil
}
