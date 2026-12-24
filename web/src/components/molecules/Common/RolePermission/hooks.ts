import { useMemo } from "react";

import type { Role } from "@reearth-cms/components/molecules/Member/types";
import { useT } from "@reearth-cms/i18n";

import { PermissionAction, RoleNoticeType } from "./types";

// Full sentences rather than templates so each language can phrase them naturally.
// Returns undefined when the role isn't blocked from the action.
export const usePermissionMessage = (action: PermissionAction, role?: Role): string | undefined => {
  const t = useT();

  return useMemo<string | undefined>(() => {
    switch (action) {
      case PermissionAction.CREATE_PROJECT:
        return role === "READER"
          ? t("Readers can't create projects. Ask an Owner or Maintainer.")
          : undefined;

      case PermissionAction.CREATE_MODEL:
        return role === "READER"
          ? t("Readers can't create models. Ask an Owner or Maintainer.")
          : undefined;

      case PermissionAction.CREATE_VIEW:
        return role === "READER" || role === "WRITER"
          ? t("Only Owners and Maintainers can create views.")
          : undefined;

      case PermissionAction.CREATE_API_KEY:
        return role === "READER" || role === "WRITER"
          ? t("Only Owners and Maintainers can create API keys.")
          : undefined;

      case PermissionAction.CONNECT_INTEGRATION:
        return role === "READER" || role === "WRITER"
          ? t("Only Owners and Maintainers can connect integrations.")
          : undefined;
    }
  }, [action, role, t]);
};

// Returns undefined when the role has nothing to be told on that page.
export const useRoleNoticeMessage = (notice: RoleNoticeType, role?: Role): string | undefined => {
  const t = useT();

  return useMemo<string | undefined>(() => {
    switch (notice) {
      case RoleNoticeType.WORKSPACE_PROJECTS:
        return role === "READER"
          ? t(
              "You're a Reader in this workspace. You can open projects but not edit them. Ask an Owner or Maintainer if you need to edit.",
            )
          : undefined;

      case RoleNoticeType.PROJECT_SETTINGS:
        switch (role) {
          case "READER":
            return t(
              "You're a Reader in this workspace. You can view these settings but not change them. Ask an Owner or Maintainer if you need to.",
            );

          case "WRITER":
            return t(
              "You're a Writer in this workspace. Only Owners and Maintainers can edit General and Request, or change project visibility.",
            );

          default:
            return undefined;
        }

      case RoleNoticeType.WORKSPACE_SETTINGS:
        return role === "READER" || role === "WRITER"
          ? t(
              "You're a {{role}} in this workspace. Only Owners and Maintainers can change these settings.",
              { role: t(role) },
            )
          : undefined;

      case RoleNoticeType.ITEM_CREATED_BY_OTHERS:
        return t("You can only edit items you created.");
    }
  }, [notice, role, t]);
};
