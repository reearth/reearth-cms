import styled from "@emotion/styled";

import InnerContent from "@reearth-cms/components/atoms/InnerContents/basic";
import ContentSection from "@reearth-cms/components/atoms/InnerContents/ContentSection";
import type { FormValues as ProjectFormValues } from "@reearth-cms/components/molecules/Common/ProjectCreationModal";
import RoleNotice from "@reearth-cms/components/molecules/Common/RolePermission/RoleNotice";
import { RoleNoticeType } from "@reearth-cms/components/molecules/Common/RolePermission/types";
import type { Role } from "@reearth-cms/components/molecules/Member/types";
import ProjectList from "@reearth-cms/components/molecules/ProjectList/ProjectList";
import CreateProjectButton from "@reearth-cms/components/molecules/Workspace/CreateProjectButton";
import Greeting from "@reearth-cms/components/molecules/Workspace/Greeting";
import type { Project, SortBy } from "@reearth-cms/components/molecules/Workspace/types";
import { AntdToken } from "@reearth-cms/utils/style";

import WorkspaceHeader from "./WorkspaceHeader";

type Props = {
  username?: string;
  privateProjectsAllowed?: boolean;
  coverImageUrl?: string;
  projects: Project[];
  loading: boolean;
  role?: Role;
  hasCreateRight: boolean;
  page: number;
  pageSize: number;
  projectSort: SortBy;
  totalCount: number;
  onProjectSearch: (value: string) => void;
  onProjectSort: (sort: SortBy) => void;
  onProjectNavigation: (projectId: string) => void;
  onProjectCreate: (values: ProjectFormValues) => Promise<void>;
  onProjectAliasCheck: (alias: string) => Promise<boolean>;
  onPageChange: (page: number, pageSize: number) => void;
};

const WorkspaceWrapper: React.FC<Props> = ({
  username,
  privateProjectsAllowed,
  coverImageUrl,
  projects,
  loading,
  role,
  hasCreateRight,
  page,
  pageSize,
  projectSort,
  totalCount,
  onProjectSearch,
  onProjectSort,
  onProjectNavigation,
  onProjectCreate,
  onProjectAliasCheck,
  onPageChange,
}) => {
  return (
    <InnerContent isFullHeight>
      <Greeting username={username} coverImageUrl={coverImageUrl} />
      <ContentSection
        title="Projects"
        headerActions={
          <CreateProjectButton
            privateProjectsAllowed={privateProjectsAllowed}
            role={role}
            hasCreateRight={hasCreateRight}
            onProjectCreate={onProjectCreate}
            onProjectAliasCheck={onProjectAliasCheck}
          />
        }
        hasPadding={false}>
        <StyledRoleNotice notice={RoleNoticeType.WORKSPACE_PROJECTS} role={role} />
        <WorkspaceHeader
          onProjectSearch={onProjectSearch}
          onProjectSort={onProjectSort}
          projectSort={projectSort}
        />
        <ProjectList
          role={role}
          hasCreateRight={hasCreateRight}
          projects={projects}
          loading={loading}
          page={page}
          pageSize={pageSize}
          totalCount={totalCount}
          onProjectNavigation={onProjectNavigation}
          onProjectCreate={onProjectCreate}
          onProjectAliasCheck={onProjectAliasCheck}
          onPageChange={onPageChange}
        />
      </ContentSection>
    </InnerContent>
  );
};

const StyledRoleNotice = styled(RoleNotice)`
  margin: ${AntdToken.SPACING.LG}px ${AntdToken.SPACING.LG}px 0;
`;

export default WorkspaceWrapper;
