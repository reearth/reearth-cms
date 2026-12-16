package thread

import (
	"slices"

	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearthx/util"
	"github.com/samber/lo"
)

type List []*Thread

func (l List) Workspaces() id.WorkspaceIDList {
	return lo.Uniq(lo.FilterMap(l, func(th *Thread, _ int) (id.WorkspaceID, bool) {
		if th == nil {
			return id.WorkspaceID{}, false
		}
		return th.Workspace(), true
	}))
}

func (l List) SortByID() List {
	m := slices.Clone(l)
	slices.SortFunc(m, func(a, b *Thread) int {
		return a.ID().Compare(b.ID())
	})
	return m
}

func (l List) Clone() List {
	return util.Map(l, func(th *Thread) *Thread { return th.Clone() })
}

func (l List) IDs() []ID {
	return util.Map(l, func(th *Thread) ID { return th.ID() })
}

func (l List) ToMap() map[ID]*Thread {
	return lo.SliceToMap(l, func(th *Thread) (ID, *Thread) { return th.ID(), th })
}
