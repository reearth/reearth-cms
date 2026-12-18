import styled from "@emotion/styled";
import { motion } from "motion/react";
import { useRef } from "react";

import Content from "@reearth-cms/components/atoms/Content";
import Layout from "@reearth-cms/components/atoms/Layout";
import Sider from "@reearth-cms/components/atoms/Sider";
import { AntdColor, AntdToken, CustomColor } from "@reearth-cms/utils/style";

import ReloadModal from "../ReloadModal";
import Uploader from "../Uploader";
import type { UploaderState } from "../Uploader/types";

const { MD } = AntdToken.SPACING;

export type InnerProps = {
  onWorkspaceModalOpen?: () => void;
};

export type Props = {
  headerComponent: React.ReactNode;
  contentComponent: React.ReactNode;
  sidebarComponent?: React.ReactNode;
  collapsedMainMenu: boolean;
  onCollapse: (collapse: boolean) => void;
  shouldPreventReload: boolean;
  isShowUploader: boolean;
  uploaderState: UploaderState;
};

const CMSWrapper: React.FC<Props> = ({
  contentComponent,
  sidebarComponent,
  headerComponent,
  collapsedMainMenu,
  onCollapse,
  shouldPreventReload,
  isShowUploader,
}) => {
  const constraintsRef = useRef<HTMLDivElement>(null);

  return (
    <DragConstraint ref={constraintsRef}>
      <Wrapper>
        <HeaderWrapper>{headerComponent}</HeaderWrapper>
        <BodyWrapper>
          {sidebarComponent && (
            <CMSSidebar
              collapsible
              collapsed={collapsedMainMenu}
              onCollapse={onCollapse}
              collapsedWidth={54}>
              {sidebarComponent}
            </CMSSidebar>
          )}
          <ContentWrapper>{contentComponent}</ContentWrapper>
        </BodyWrapper>

        {isShowUploader && <Uploader constraintsRef={constraintsRef} />}

        <ReloadModal shouldPreventReload={shouldPreventReload} />
      </Wrapper>
    </DragConstraint>
  );
};

const Wrapper = styled(Layout)`
  height: 100vh;
`;

const DragConstraint = styled(motion.div)``;

const BodyWrapper = styled(Layout)`
  margin-top: 48px;
`;

const ContentWrapper = styled(Content)`
  overflow: auto;
  height: 100%;
`;

const CMSSidebar = styled(Sider)`
  border-right: 1px solid rgba(5, 5, 5, 0.06);

  && {
    background-color: ${AntdColor.NEUTRAL.BG_WHITE};
    padding-bottom: 38px;
  }
  .ant-layout-sider-trigger {
    background-color: ${AntdColor.NEUTRAL.BG_WHITE};
    border-top: 1px solid ${AntdColor.NEUTRAL.BORDER_SECONDARY};
    color: ${CustomColor.SIDEBAR_TEXT};
    text-align: left;
    padding: 0 ${MD}px;
    margin: 0;
    height: 38px;
    line-height: 38px;
    border-right: 1px solid rgba(5, 5, 5, 0.06);
  }
  .ant-layout-sider-children {
    display: flex;
    flex-direction: column;
    justify-content: space-between;
  }
  .ant-menu-inline {
    border-right: 1px solid white;
  }
  .ant-menu-vertical {
    border-right: none;
  }
`;

const HeaderWrapper = styled.div`
  position: fixed;
  z-index: 1;
  width: 100%;
`;

export default CMSWrapper;
