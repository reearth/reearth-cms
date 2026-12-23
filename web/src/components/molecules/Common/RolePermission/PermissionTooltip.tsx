import type { TooltipProps } from "antd";

import Tooltip from "@reearth-cms/components/atoms/Tooltip";

import { usePermissionMessage } from "./hooks";
import type { PermissionAction } from "./types";

type Props = {
  allowed: boolean;
  action: PermissionAction;
  placement?: TooltipProps["placement"];
  children: React.ReactNode;
};

const PermissionTooltip: React.FC<Props> = ({ allowed, action, placement, children }) => {
  const message = usePermissionMessage(action);

  return (
    <Tooltip title={allowed ? undefined : message} placement={placement}>
      {children}
    </Tooltip>
  );
};

export default PermissionTooltip;
