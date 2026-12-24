import type { TooltipProps } from "antd";

import Tooltip from "@reearth-cms/components/atoms/Tooltip";
import type { Role } from "@reearth-cms/components/molecules/Member/types";

import { usePermissionMessage } from "./hooks";
import type { PermissionAction } from "./types";

type Props = {
  role?: Role;
  action: PermissionAction;
  placement?: TooltipProps["placement"];
  children: React.ReactNode;
};

const PermissionTooltip: React.FC<Props> = ({ role, action, placement, children }) => {
  const message = usePermissionMessage(action, role);

  return (
    <Tooltip title={message} placement={placement}>
      {children}
    </Tooltip>
  );
};

export default PermissionTooltip;
