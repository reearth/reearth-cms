import styled from "@emotion/styled";
import type { MouseEvent } from "react";

import Icon from "@reearth-cms/components/atoms/Icon";
import { useT } from "@reearth-cms/i18n";
import { AntdColor, AntdToken } from "@reearth-cms/utils/style";

type Props = {
  label: string;
  description: string;
  url?: string;
};

const LicenseOptionItem: React.FC<Props> = ({ label, description, url }) => {
  const t = useT();

  // Keeps the link from also selecting the option it sits in.
  const handleLinkClick = (e: MouseEvent<HTMLAnchorElement>): void => {
    e.stopPropagation();
  };

  return (
    <Wrapper>
      <Header>
        <Label>{label}</Label>
        {url && (
          <ExternalLink
            href={url}
            target="_blank"
            rel="noopener noreferrer"
            aria-label={t("Learn more")}
            onClick={handleLinkClick}>
            <Icon icon="LinkOutlined" size={12} />
          </ExternalLink>
        )}
      </Header>
      <Description>{description}</Description>
    </Wrapper>
  );
};

export default LicenseOptionItem;

const Wrapper = styled.div`
  white-space: normal;
`;

const Header = styled.div`
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: ${AntdToken.SPACING.XS}px;
`;

const Label = styled.span`
  font-weight: ${AntdToken.FONT_WEIGHT.MEDIUM};
`;

const ExternalLink = styled.a`
  flex-shrink: 0;
  color: ${AntdColor.NEUTRAL.TEXT_TERTIARY};
  &:hover {
    color: ${AntdColor.NEUTRAL.TEXT};
  }
`;

const Description = styled.p`
  margin: 0;
  font-size: ${AntdToken.FONT.SIZE_SM}px;
  line-height: ${AntdToken.LINE_HEIGHT.SM}px;
  color: ${AntdColor.NEUTRAL.TEXT_TERTIARY};
`;
