import { useState, useCallback } from "react";

import Button from "@reearth-cms/components/atoms/Button";
import Icon from "@reearth-cms/components/atoms/Icon";
import type { FormValues } from "@reearth-cms/components/molecules/Common/ProjectCreationModal";
import ProjectCreationModal from "@reearth-cms/components/molecules/Common/ProjectCreationModal";
import PermissionTooltip from "@reearth-cms/components/molecules/Common/RolePermission/PermissionTooltip";
import { PermissionAction } from "@reearth-cms/components/molecules/Common/RolePermission/types";
import type { Role } from "@reearth-cms/components/molecules/Member/types";
import { useT } from "@reearth-cms/i18n";

type Props = {
  privateProjectsAllowed?: boolean;
  role?: Role;
  hasCreateRight: boolean;
  onProjectCreate: (values: FormValues) => Promise<void>;
  onProjectAliasCheck: (alias: string) => Promise<boolean>;
};

const CreateProjectButton: React.FC<Props> = ({
  privateProjectsAllowed,
  role,
  hasCreateRight,
  onProjectCreate,
  onProjectAliasCheck,
}) => {
  const t = useT();
  const [projectModalShown, setProjectModalShown] = useState(false);

  const handleProjectModalOpen = useCallback(() => setProjectModalShown(true), []);

  const handleProjectModalClose = useCallback(() => {
    setProjectModalShown(false);
  }, []);

  const handleSubmit = useCallback(
    async (values: FormValues) => {
      try {
        await onProjectCreate(values);
        setProjectModalShown(false);
      } catch (e) {
        console.error(e);
      }
    },
    [onProjectCreate],
  );

  return (
    <>
      <PermissionTooltip role={role} action={PermissionAction.CREATE_PROJECT} placement="left">
        <Button
          onClick={handleProjectModalOpen}
          type="primary"
          icon={<Icon icon="plus" />}
          disabled={!hasCreateRight}>
          {t("New Project")}
        </Button>
      </PermissionTooltip>
      <ProjectCreationModal
        privateProjectsAllowed={privateProjectsAllowed}
        open={projectModalShown}
        onClose={handleProjectModalClose}
        onSubmit={handleSubmit}
        onProjectAliasCheck={onProjectAliasCheck}
      />
    </>
  );
};

export default CreateProjectButton;
