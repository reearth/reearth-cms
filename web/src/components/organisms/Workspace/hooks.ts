import { useMutation, useQuery } from "@apollo/client/react";
import { useCallback, useMemo } from "react";
import { useNavigate, useSearchParams } from "react-router-dom";
import { z } from "zod";

import Notification from "@reearth-cms/components/atoms/Notification";
import type { FormValues as ProjectFormValues } from "@reearth-cms/components/molecules/Common/ProjectCreationModal";
import type { FormValues as WorkspaceFormValues } from "@reearth-cms/components/molecules/Common/WorkspaceCreationModal";
import type { SortBy } from "@reearth-cms/components/molecules/Workspace/types";
import { fromGraphQLProject } from "@reearth-cms/components/organisms/DataConverters/project";
import { fromGraphQLWorkspace } from "@reearth-cms/components/organisms/DataConverters/setting";
import { useProjectCreate } from "@reearth-cms/components/organisms/Project/hooks/useProjectCreate";
import type {
  Workspace as GQLWorkspace,
  Project as GQLProject,
} from "@reearth-cms/gql/__generated__/graphql.generated";
import { GetProjectsDocument } from "@reearth-cms/gql/__generated__/project.generated";
import { GetMeDocument } from "@reearth-cms/gql/__generated__/user.generated";
import { CreateWorkspaceDocument } from "@reearth-cms/gql/__generated__/workspace.generated";
import { useT } from "@reearth-cms/i18n";
import { useUserRights, useWorkspace } from "@reearth-cms/state";

const INITIAL_PAGE = 1;
const INITIAL_PAGE_SIZE = 10;
// offset pagination is capped at 100 by the server
const MAX_PAGE_SIZE = 100;
const INITIAL_PAGE_SORT: SortBy = "updatedat";
const INITIAL_SEARCH_TERM = "";

// keys are the URL search param names; each field falls back on its own so one bad value
// doesn't reset the others
const ListParamsSchema = z.object({
  keyword: z.string().catch(INITIAL_SEARCH_TERM),
  sort: z.enum(["updatedat", "id", "name"] satisfies SortBy[]).catch(INITIAL_PAGE_SORT),
  page: z.coerce.number().int().positive().catch(INITIAL_PAGE),
  pageSize: z.coerce.number().int().positive().max(MAX_PAGE_SIZE).catch(INITIAL_PAGE_SIZE),
});

type ListParams = z.infer<typeof ListParamsSchema>;

const LIST_PARAM_DEFAULTS: ListParams = ListParamsSchema.parse({});

export default () => {
  const t = useT();
  const navigate = useNavigate();
  const coverImageUrl = window.REEARTH_CONFIG?.coverImageUrl;

  const [currentWorkspace, setCurrentWorkspace] = useWorkspace();

  const [searchParams, setSearchParams] = useSearchParams();

  const {
    keyword: searchedProjectName,
    sort: projectSort,
    page,
    pageSize,
  } = useMemo<ListParams>(
    () => ListParamsSchema.parse(Object.fromEntries(searchParams)),
    [searchParams],
  );

  // defaults are dropped so the plain /workspace/:id URL stays the first page
  const updateListParams = useCallback(
    (next: Partial<ListParams>) => {
      setSearchParams(
        prev => {
          const params = new URLSearchParams(prev);
          (Object.keys(next) as (keyof ListParams)[]).forEach(key => {
            const value = next[key];
            if (value === undefined || value === LIST_PARAM_DEFAULTS[key]) {
              params.delete(key);
            } else {
              params.set(key, String(value));
            }
          });
          return params;
        },
        { replace: true },
      );
    },
    [setSearchParams],
  );

  const [userRights] = useUserRights();
  const hasCreateRight = useMemo(() => !!userRights?.project.create, [userRights?.project.create]);

  const workspaceId = currentWorkspace?.id;

  const { data: meData } = useQuery(GetMeDocument);
  const username = useMemo(() => meData?.me?.name || "", [meData?.me?.name]);

  const {
    data,
    loading,
    refetch: projectsRefetch,
  } = useQuery(GetProjectsDocument, {
    variables: {
      workspaceId: workspaceId ?? "",
      keyword: searchedProjectName,
      sort: { key: projectSort, reverted: projectSort !== "name" },
      pagination: { first: pageSize, offset: (page - 1) * pageSize },
    },
    skip: !workspaceId,
  });

  const projects = useMemo(
    () =>
      data?.projects.nodes
        .map(project => (project ? fromGraphQLProject(project as GQLProject) : undefined))
        .filter(project => !!project) ?? [],
    [data?.projects.nodes],
  );

  const {
    privateProjectsAllowed,
    handleProjectCreate: createProject,
    handleProjectAliasCheck,
  } = useProjectCreate(workspaceId);

  const handleProjectSearch = useCallback(
    (value: string) => {
      updateListParams({ keyword: value, sort: INITIAL_PAGE_SORT, page: INITIAL_PAGE });
    },
    [updateListParams],
  );

  const handleProjectSort = useCallback(
    (sort: SortBy) => {
      updateListParams({ sort, page: INITIAL_PAGE });
    },
    [updateListParams],
  );

  const handlePageChange = useCallback<(page: number, pageSize: number) => void>(
    (page, pageSize) => void updateListParams({ page, pageSize }),
    [updateListParams],
  );

  const handleProjectCreate = useCallback<(data: ProjectFormValues) => Promise<void>>(
    async data => {
      await createProject(data);
      updateListParams({ sort: INITIAL_PAGE_SORT, page: INITIAL_PAGE });
      projectsRefetch();
    },
    [createProject, updateListParams, projectsRefetch],
  );

  const handleProjectNavigation = useCallback<(projectId: string) => void>(
    projectId => {
      if (!workspaceId || !projectId) return;
      navigate(`/workspace/${workspaceId}/project/${projectId}`);
    },
    [workspaceId, navigate],
  );

  const [createWorkspaceMutation] = useMutation(CreateWorkspaceDocument, {
    refetchQueries: ["GetMe"],
  });
  const handleWorkspaceCreate = useCallback(
    async (data: WorkspaceFormValues) => {
      const results = await createWorkspaceMutation({
        variables: { name: data.name },
      });
      if (results.data?.createWorkspace) {
        Notification.success({ message: t("Successfully created workspace!") });
        setCurrentWorkspace(
          fromGraphQLWorkspace(results.data.createWorkspace.workspace as GQLWorkspace),
        );
        // a new workspace URL starts without list params
        navigate(`/workspace/${results.data.createWorkspace.workspace.id}`);
      }
      projectsRefetch();
    },
    [createWorkspaceMutation, setCurrentWorkspace, projectsRefetch, navigate, t],
  );

  return {
    username,
    privateProjectsAllowed,
    coverImageUrl,
    projects,
    loading,
    hasCreateRight,
    page,
    pageSize,
    projectSort,
    searchedProjectName,
    totalCount: data?.projects.totalCount ?? 0,
    handleProjectSearch,
    handleProjectSort,
    handleProjectCreate,
    handleProjectNavigation,
    handleWorkspaceCreate,
    handleProjectAliasCheck,
    projectsRefetch,
    handlePageChange,
  };
};
