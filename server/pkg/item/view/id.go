package view

import (
	"github.com/reearth/reearth-cms/server/pkg/id"
)

type ID = id.ViewID
type IDList = id.ViewIDList
type UserID = id.UserID
type ProjectID = id.ProjectID
type ModelID = id.ModelID
type SchemaID = id.SchemaID

var ErrInvalidID = id.ErrInvalidID

var NewID = id.NewViewID
var NewProjectID = id.NewProjectID
var NewModelID = id.NewModelID
var NewSchemaID = id.NewSchemaID
var NewUserID = id.NewUserID
