// Actions a role can be blocked from; each maps to one tooltip sentence.
export enum PermissionAction {
  CREATE_PROJECT = "CREATE_PROJECT",
  CREATE_MODEL = "CREATE_MODEL",
  CREATE_VIEW = "CREATE_VIEW",
  CREATE_API_KEY = "CREATE_API_KEY",
  CONNECT_INTEGRATION = "CONNECT_INTEGRATION",
}

// Pages that show a banner when the role can't (fully) edit them.
export enum RoleNoticeType {
  WORKSPACE_PROJECTS = "WORKSPACE_PROJECTS",
  PROJECT_SETTINGS = "PROJECT_SETTINGS",
  MEMBERS = "MEMBERS",
  WORKSPACE_SETTINGS = "WORKSPACE_SETTINGS",
  ITEM_CREATED_BY_OTHERS = "ITEM_CREATED_BY_OTHERS",
}
