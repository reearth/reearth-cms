import InnerContent from "@reearth-cms/components/atoms/InnerContents/basic";
import ContentSection from "@reearth-cms/components/atoms/InnerContents/ContentSection";
import type { FormValues as ProjectFormValues } from "@reearth-cms/components/molecules/Common/ProjectCreationModal";
import ProjectList from "@reearth-cms/components/molecules/ProjectList/ProjectList";
import CreateProjectButton from "@reearth-cms/components/molecules/Workspace/CreateProjectButton";
import Greeting from "@reearth-cms/components/molecules/Workspace/Greeting";
import type { Project, SortBy } from "@reearth-cms/components/molecules/Workspace/types";

import WorkspaceHeader from "./WorkspaceHeader";

type Props = {
  username?: string;
  privateProjectsAllowed?: boolean;
  coverImageUrl?: string;
  projects: Project[];
  loading: boolean;
  hasCreateRight: boolean;
  page: number;
  pageSize: number;
  projectSort: SortBy;
  searchTerm?: string;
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
  hasCreateRight,
  page,
  pageSize,
  projectSort,
  searchTerm,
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
            hasCreateRight={hasCreateRight}
            onProjectCreate={onProjectCreate}
            onProjectAliasCheck={onProjectAliasCheck}
          />
        }
        hasPadding={false}>
        <WorkspaceHeader
          onProjectSearch={onProjectSearch}
          onProjectSort={onProjectSort}
          projectSort={projectSort}
          searchTerm={searchTerm}
        />
        <ProjectList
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

export default WorkspaceWrapper;
