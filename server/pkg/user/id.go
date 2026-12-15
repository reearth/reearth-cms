package user

import (
	"github.com/reearth/reearth-cms/server/pkg/id"
)

type ID = id.UserID
type IDList = id.UserIDList
type WorkspaceID = id.WorkspaceID

var NewID = id.NewUserID
var MustID = id.MustUserID
var IDFrom = id.UserIDFrom
var IDFromRef = id.UserIDFromRef
var IDListFrom = id.UserIDListFrom
var ErrInvalidID = id.ErrInvalidID
