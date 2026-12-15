package user

import "github.com/samber/lo"

type List []*User

func (l List) IDs() IDList {
	return lo.FilterMap(l, func(u *User, _ int) (ID, bool) {
		if u == nil {
			return ID{}, false
		}
		return u.ID(), true
	})
}

func (l List) Clone() List {
	if l == nil {
		return nil
	}
	return lo.Map(l, func(u *User, _ int) *User { return u.Clone() })
}
