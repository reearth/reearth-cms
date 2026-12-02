package interactor

import (
	"context"
	"errors"

	"github.com/reearth/reearth-cms/server/internal/usecase"
	"github.com/reearth/reearth-cms/server/internal/usecase/gateway"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/internal/usecase/repo"
	"github.com/reearth/reearth-cms/server/pkg/rbac"
	"github.com/reearth/reearth-cms/server/pkg/workspacesettings"
	"github.com/reearth/reearthx/account/accountdomain"
	"github.com/reearth/reearthx/rerror"
	"github.com/samber/lo"
)

type WorkspaceSettings struct {
	repos    *repo.Container
	gateways *gateway.Container
}

func NewWorkspaceSettings(r *repo.Container, g *gateway.Container) interfaces.WorkspaceSettings {
	return &WorkspaceSettings{
		repos:    r,
		gateways: g,
	}
}

func (ws *WorkspaceSettings) authz() gateway.Authorization {
	if ws.gateways == nil {
		return nil
	}
	return ws.gateways.Authorization
}

func (ws *WorkspaceSettings) Fetch(ctx context.Context, wid accountdomain.WorkspaceIDList, op *usecase.Operator) (result workspacesettings.List, err error) {
	if len(wid) > 0 {
		if err := doCheckPermission(ctx, ws.gateways, rbac.ResourceWorkspaceSettings, rbac.ActionRead, wid...); err != nil {
			return nil, err
		}
	}
	if !lo.EveryBy(wid, func(id accountdomain.WorkspaceID) bool {
		return op.IsReadableWorkspace(id)
	}) {
		return nil, interfaces.ErrOperationDenied
	}
	return ws.repos.WorkspaceSettings.FindByIDs(ctx, wid)
}

func (ws *WorkspaceSettings) UpdateOrCreate(ctx context.Context, inp interfaces.UpdateOrCreateWorkspaceSettingsParam, op *usecase.Operator) (result *workspacesettings.WorkspaceSettings, err error) {
	wss, err := ws.repos.WorkspaceSettings.FindByID(ctx, inp.ID)
	if err != nil && !errors.Is(err, rerror.ErrNotFound) {
		return nil, err
	}

	return Run1(ctx, op, ws.repos, Usecase().WithMaintainableWorkspaces(inp.ID).
		WithPermission(ws.authz(), rbac.ResourceWorkspaceSettings, rbac.ActionUpdate, inp.ID).
		Transaction(),
		func(ctx context.Context) (_ *workspacesettings.WorkspaceSettings, err error) {
			if wss == nil {
				wsb := workspacesettings.New().
					ID(inp.ID)

				wss, err = wsb.Build()
				if err != nil {
					return nil, err
				}
			}
			if inp.Tiles != nil {
				if err := wss.SetTiles(inp.Tiles); err != nil {
					return nil, err
				}
			}
			if inp.Terrains != nil {
				if err := wss.SetTerrains(inp.Terrains); err != nil {
					return nil, err
				}
			}
			if err := ws.repos.WorkspaceSettings.Save(ctx, wss); err != nil {
				return nil, err
			}
			return wss, nil
		})
}

func (ws *WorkspaceSettings) Delete(ctx context.Context, inp interfaces.DeleteWorkspaceSettingsParam, op *usecase.Operator) error {
	return Run0(ctx, op, ws.repos, Usecase().WithMaintainableWorkspaces(inp.ID).
		WithPermission(ws.authz(), rbac.ResourceWorkspaceSettings, rbac.ActionDelete, inp.ID).
		Transaction(),
		func(ctx context.Context) error {
			// Deleting a workspace does not cascade to its projects yet,
			// so reject deletion while the workspace still has projects.
			count, err := ws.repos.Project.CountByWorkspace(ctx, inp.ID)
			if err != nil {
				return err
			}
			if count > 0 {
				return interfaces.ErrWorkspaceHasProjects
			}
			return ws.repos.WorkspaceSettings.Remove(ctx, inp.ID)
		})
}
