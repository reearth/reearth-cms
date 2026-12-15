package request

import (
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/samber/lo"
)

type List []*Request

func (l List) Workspaces() id.WorkspaceIDList {
	return lo.Uniq(lo.FilterMap(l, func(r *Request, _ int) (id.WorkspaceID, bool) {
		if r == nil {
			return id.WorkspaceID{}, false
		}
		return r.Workspace(), true
	}))
}

func (l List) Clone() List {
	if l == nil {
		return nil
	}
	return lo.Map(l, func(r *Request, _ int) *Request { return r.Clone() })
}

func (l List) UpdateStatus(state State) {
	for _, request := range l {
		request.SetState(state)
	}
}
