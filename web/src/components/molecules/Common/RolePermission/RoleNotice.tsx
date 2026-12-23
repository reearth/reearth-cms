import Alert from "@reearth-cms/components/atoms/Alert";
import type { Role } from "@reearth-cms/components/molecules/Member/types";

import { useRoleNoticeMessage } from "./hooks";
import type { RoleNoticeType } from "./types";

type Props = {
  notice: RoleNoticeType;
  role?: Role;
  className?: string;
};

const RoleNotice: React.FC<Props> = ({ notice, role, className }) => {
  const message = useRoleNoticeMessage(notice, role);

  if (!message) return null;
  return <Alert className={className} type="info" showIcon message={message} />;
};

export default RoleNotice;
