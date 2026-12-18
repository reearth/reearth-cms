import styled from "@emotion/styled";

import type { MenuProps } from "@reearth-cms/components/atoms/Dropdown";
import Dropdown from "@reearth-cms/components/atoms/Dropdown";
import Icon from "@reearth-cms/components/atoms/Icon";
import type { IconName } from "@reearth-cms/components/atoms/Icon/icons";
import Tooltip from "@reearth-cms/components/atoms/Tooltip";
import { AntdToken, CustomColor } from "@reearth-cms/utils/style";

import { StyledDropdownMenu } from "./Dropdown";

type Props = {
  icon: IconName;
  title: string;
  items?: MenuProps["items"];
  onClick?: () => void;
  testId?: string;
};

const HeaderIconButton: React.FC<Props> = ({ icon, title, items, onClick, testId }) => {
  const button = (
    <Tooltip title={title}>
      <IconButton type="button" aria-label={title} onClick={onClick} data-testid={testId}>
        <Icon icon={icon} size={16} />
      </IconButton>
    </Tooltip>
  );

  return items ? (
    <Dropdown
      menu={{ items }}
      trigger={["click"]}
      placement="bottomRight"
      popupRender={menu => <StyledDropdownMenu>{menu}</StyledDropdownMenu>}>
      {button}
    </Dropdown>
  ) : (
    button
  );
};

const IconButton = styled.button`
  display: flex;
  align-items: center;
  justify-content: center;
  padding: ${AntdToken.SPACING.XXS}px;
  border: none;
  background: none;
  color: ${CustomColor.HEADER_TEXT};
  cursor: pointer;
`;

export default HeaderIconButton;
