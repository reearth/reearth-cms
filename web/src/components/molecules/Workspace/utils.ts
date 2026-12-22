import type { Role } from "@reearth-cms/components/molecules/Member/types";

import type { UserMember, Workspace } from "./types";

// eslint-disable-next-line @typescript-eslint/no-extraneous-class
export abstract class WorkspaceUtils {
  public static findUserRole(workspace: Workspace, userId?: string): Role | undefined {
    if (!userId) return undefined;
    const member = workspace.members?.find(
      (member): member is UserMember => "userId" in member && member.userId === userId,
    );
    return member?.role;
  }
}
