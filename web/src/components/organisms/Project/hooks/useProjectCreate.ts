import { useLazyQuery, useMutation, useQuery } from "@apollo/client/react";
import { useCallback, useMemo } from "react";

import Notification from "@reearth-cms/components/atoms/Notification";
import type { FormValues as ProjectFormValues } from "@reearth-cms/components/molecules/Common/ProjectCreationModal";
import {
  CheckProjectAliasDocument,
  CheckProjectLimitsDocument,
  CreateProjectDocument,
} from "@reearth-cms/gql/__generated__/project.generated";
import { useT } from "@reearth-cms/i18n";

export const useProjectCreate = (workspaceId?: string) => {
  const t = useT();

  const [createNewProject] = useMutation(CreateProjectDocument, {
    refetchQueries: ["GetProjects"],
  });

  const handleProjectCreate = useCallback<(data: ProjectFormValues) => Promise<string>>(
    async data => {
      if (!workspaceId) throw new Error();

      const project = await createNewProject({
        variables: {
          workspaceId,
          name: data.name,
          alias: data.alias,
          description: data.description,
          visibility: data.visibility,
          license: data.license,
        },
      });

      if (project.error || !project.data?.createProject) {
        Notification.error({ message: t("Failed to create project.") });
        throw new Error();
      }

      Notification.success({ message: t("Successfully created project!") });

      return project.data.createProject.project.id;
    },
    [createNewProject, workspaceId, t],
  );

  const [CheckProjectAlias] = useLazyQuery(CheckProjectAliasDocument, {
    fetchPolicy: "no-cache",
  });

  const handleProjectAliasCheck = useCallback<(alias: string) => Promise<boolean>>(
    async alias => {
      if (!alias) return false;

      if (!workspaceId) {
        throw new Error("Workspace ID is required to check project alias");
      }
      const response = await CheckProjectAlias({ variables: { workspaceId, alias } });
      return response.data ? response.data.checkProjectAlias.available : false;
    },
    [CheckProjectAlias, workspaceId],
  );

  const { data: projectLimitsData } = useQuery(CheckProjectLimitsDocument, {
    variables: { workspaceId: workspaceId ?? "" },
    skip: !workspaceId,
  });

  const privateProjectsAllowed = useMemo<boolean>(
    () => projectLimitsData?.checkWorkspaceProjectLimits?.privateProjectsAllowed ?? false,
    [projectLimitsData],
  );

  return {
    privateProjectsAllowed,
    handleProjectCreate,
    handleProjectAliasCheck,
  };
};
