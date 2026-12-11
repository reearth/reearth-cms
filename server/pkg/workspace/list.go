package workspace

import "github.com/samber/lo"

type List []*Workspace

func (l List) IDs() IDList {
	return lo.FilterMap(l, func(w *Workspace, _ int) (ID, bool) {
		if w == nil {
			return ID{}, false
		}
		return w.ID(), true
	})
}

// FilterByUserRole keeps the workspaces where u has exactly role r.
func (l List) FilterByUserRole(u UserID, r Role) List {
	return lo.Filter(l, func(w *Workspace, _ int) bool {
		if w == nil {
			return false
		}
		m, ok := w.User(u)
		return ok && m.Role == r
	})
}

// FilterByIntegrationRole keeps the workspaces where i has exactly role r.
func (l List) FilterByIntegrationRole(i IntegrationID, r Role) List {
	return lo.Filter(l, func(w *Workspace, _ int) bool {
		if w == nil {
			return false
		}
		m, ok := w.Integration(i)
		return ok && m.Role == r
	})
}

func (l List) Clone() List {
	if l == nil {
		return nil
	}
	return lo.Map(l, func(w *Workspace, _ int) *Workspace { return w.Clone() })
}
