package gql

import (
	"context"

	"github.com/reearth/reearth-cms/server/internal/adapter/gql/gqlmodel"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/workspace"
	"github.com/reearth/reearthx/util"
	"github.com/samber/lo"
)

type WorkspaceLoader struct {
	usecase interfaces.Workspace
}

func NewWorkspaceLoader(usecase interfaces.Workspace) *WorkspaceLoader {
	return &WorkspaceLoader{usecase: usecase}
}

func (c *WorkspaceLoader) Fetch(ctx context.Context, ids []gqlmodel.ID) ([]*gqlmodel.Workspace, []error) {
	wIDs, err := util.TryMap(ids, gqlmodel.ToID[id.Workspace])
	if err != nil {
		return nil, []error{err}
	}

	res, err := c.usecase.Fetch(ctx, wIDs, getOperator(ctx))
	if err != nil {
		return nil, []error{err}
	}

	return lo.Map(wIDs, func(wid id.WorkspaceID, _ int) *gqlmodel.Workspace {
		w, ok := lo.Find(res, func(w *workspace.Workspace) bool {
			return w != nil && w.ID() == wid
		})
		if !ok {
			return nil
		}
		return gqlmodel.ToWorkspace(w)
	}), nil
}

func (c *WorkspaceLoader) FindByUser(ctx context.Context, uid gqlmodel.ID) ([]*gqlmodel.Workspace, error) {
	userid, err := gqlmodel.ToID[id.User](uid)
	if err != nil {
		return nil, err
	}

	res, err := c.usecase.FindByUser(ctx, userid, getOperator(ctx))
	if err != nil {
		return nil, err
	}
	workspaces := make([]*gqlmodel.Workspace, 0, len(res))
	for _, t := range res {
		workspaces = append(workspaces, gqlmodel.ToWorkspace(t))
	}
	return workspaces, nil
}
