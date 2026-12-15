package repo

import (
	"github.com/reearth/reearthx/i18n"
	"github.com/reearth/reearthx/rerror"
)

// ErrInvalidCursor is returned by paginated finds when the cursor does not
// point to an existing document.
var ErrInvalidCursor = rerror.NewE(i18n.T("invalid cursor"))
