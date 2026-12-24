import WorkspaceWrapper from "@reearth-cms/components/molecules/Workspace";

import useHooks from "./hooks";

const Workspace: React.FC = () => {
  const {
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
    handleProjectSearch,
    handleProjectSort,
    handleProjectCreate,
    handleProjectNavigation,
    handleProjectAliasCheck,
    handlePageChange,
  } = useHooks();

  return (
    <WorkspaceWrapper
      username={username}
      privateProjectsAllowed={privateProjectsAllowed}
      coverImageUrl={coverImageUrl}
      projects={projects}
      loading={loading}
      role={role}
      hasCreateRight={hasCreateRight}
      page={page}
      pageSize={pageSize}
      projectSort={projectSort}
      totalCount={totalCount}
      onProjectSearch={handleProjectSearch}
      onProjectSort={handleProjectSort}
      onProjectNavigation={handleProjectNavigation}
      onProjectCreate={handleProjectCreate}
      onProjectAliasCheck={handleProjectAliasCheck}
      onPageChange={handlePageChange}
    />
  );
};

export default Workspace;
