package gql

import (
	"context"
	"strings"

	"github.com/reearth/reearth-cms/server/internal/adapter/gql/gqlmodel"
	"github.com/reearth/reearth-cms/server/internal/usecase/interfaces"
	"github.com/reearth/reearth-cms/server/pkg/id"
	"github.com/reearth/reearth-cms/server/pkg/user"
	"github.com/reearth/reearthx/util"
	"github.com/samber/lo"
)

type UserLoader struct {
	usecase interfaces.User
}

func NewUserLoader(usecase interfaces.User) *UserLoader {
	return &UserLoader{usecase: usecase}
}

func (c *UserLoader) Fetch(ctx context.Context, ids []gqlmodel.ID) ([]*gqlmodel.User, []error) {
	uIDs, err := util.TryMap(ids, gqlmodel.ToID[id.User])
	if err != nil {
		return nil, []error{err}
	}

	res, err := c.usecase.FetchByIDs(ctx, uIDs)
	if err != nil {
		return nil, []error{err}
	}

	return lo.Map(uIDs, func(uid id.UserID, _ int) *gqlmodel.User {
		u, ok := lo.Find(res, func(u *user.User) bool {
			return u != nil && u.ID() == uid
		})
		if !ok {
			return nil
		}
		return gqlmodel.ToUser(u)
	}), nil
}

// Search finds users to invite to a workspace. Names match partially; a keyword
// containing "@" matches only the user with that exact email (see gateway.AccountUsers).
// The GraphQL User type has no email field; only Me exposes the signed-in user's own email.
func (c *UserLoader) Search(ctx context.Context, keyword string) ([]*gqlmodel.User, error) {
	res, err := c.usecase.Search(ctx, strings.TrimSpace(keyword))
	if err != nil {
		return nil, err
	}
	return lo.FilterMap(res, func(u *user.User, _ int) (*gqlmodel.User, bool) {
		if u == nil {
			return nil, false
		}
		return gqlmodel.ToUser(u), true
	}), nil
}
