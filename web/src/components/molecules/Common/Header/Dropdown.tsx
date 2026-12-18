import styled from "@emotion/styled";

import type { MenuProps } from "@reearth-cms/components/atoms/Dropdown";
import DropdownAtom from "@reearth-cms/components/atoms/Dropdown";
import Icon from "@reearth-cms/components/atoms/Icon";
import UserAvatar from "@reearth-cms/components/atoms/UserAvatar";
import { AntdColor, AntdToken, CustomColor } from "@reearth-cms/utils/style";

type Props = {
  items: MenuProps["items"];
  name?: string;
  profilePictureUrl?: string;
  personal: boolean;
  showName?: boolean;
  showArrow?: boolean;
  testId?: string;
  ariaLabel?: string;
};

const Dropdown: React.FC<Props> = ({
  items,
  name,
  profilePictureUrl,
  personal,
  showName,
  showArrow,
  testId,
  ariaLabel,
  ...props
}) => {
  return (
    <StyledDropdown
      menu={{ items }}
      trigger={["click"]}
      popupRender={menu => <StyledDropdownMenu>{menu}</StyledDropdownMenu>}
      {...props}>
      <Trigger
        type="button"
        aria-label={ariaLabel}
        onClick={e => e.preventDefault()}
        data-testid={testId}>
        <UserAvatar
          username={name ?? ""}
          profilePictureUrl={personal ? profilePictureUrl : ""}
          shape={personal ? "circle" : "square"}
          size={"small"}
        />
        {showName && <Text>{name}</Text>}
        {showArrow && <StyledIcon icon="caretDown" />}
      </Trigger>
    </StyledDropdown>
  );
};

export default Dropdown;

const StyledDropdown = styled(DropdownAtom)`
  padding: 0 0 0 10px;
  color: ${AntdColor.NEUTRAL.BG_WHITE};
  background-color: ${CustomColor.HEADER_BG};

  .anticon,
  .anticon-caret-down {
    color: ${CustomColor.HEADER_TEXT};
  }
`;
export const StyledDropdownMenu = styled.div`
  .ant-dropdown-menu {
    background-color: ${AntdColor.NEUTRAL.BG_WHITE} !important;
    min-width: 190px;
    max-width: 205px;
  }
  .ant-dropdown-menu-item-divider {
    background-color: ${CustomColor.HEADER_DIVIDER};
  }
  .ant-dropdown-menu-item-group-title {
    font-weight: ${AntdToken.FONT_WEIGHT.NORMAL};
    font-size: ${AntdToken.FONT.SIZE_SM}px;
    line-height: ${AntdToken.LINE_HEIGHT.BASE}px;
    user-select: none;
  }
  .ant-dropdown-menu-item-group-list {
    max-height: 50vh;
    overflow: hidden auto;
  }
  .ant-dropdown-menu-item-active {
    background-color: ${CustomColor.HEADER_BG};
  }

  .ant-avatar {
    flex-shrink: 0;
  }
  .ant-dropdown-menu-title-content {
    min-width: 0;
  }
  // antd renders the extra slot inline, so an icon there sits on the 12px text baseline instead of the row's center
  .ant-dropdown-menu-item-extra {
    display: flex;
    align-items: center;
  }

  svg {
    width: 16px;
    height: 16px;
  }
`;

const StyledIcon = styled(Icon)`
  color: ${AntdColor.GREY.GREY_8};
`;

// flex-centers the avatar; as an inline box it sat on the header's 41px line-height baseline
// padding is owned by StyledDropdown (antd forwards its className here), so it's not reset in this component
const Trigger = styled.button`
  border: none;
  background: none;
  font: inherit;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: ${AntdToken.SPACING.XS}px;

  &,
  &:hover {
    color: ${CustomColor.HEADER_TEXT};
  }
`;

const Text = styled.span`
  max-width: 300px;
  margin: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  font-weight: ${AntdToken.FONT_WEIGHT.BOLD};
`;
