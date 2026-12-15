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
      <Label>{label}</Label>
      <Description>
        {description}
        {url && (
          <ExternalLink
            href={url}
            target="_blank"
            rel="noopener noreferrer"
            aria-label={t("Learn more")}
            onClick={handleLinkClick}>
            <Icon icon="exportOutlined" size={12} />
          </ExternalLink>
        )}
      </Description>
    </Wrapper>
  );
};

export default LicenseOptionItem;

const Wrapper = styled.div`
  white-space: normal;
`;

const Label = styled.span`
  font-weight: ${AntdToken.FONT_WEIGHT.MEDIUM};
`;

const ExternalLink = styled.a`
  display: inline-flex;
  vertical-align: middle;
  margin-left: ${AntdToken.SPACING.XXS}px;
  /* TODO: replace with the Re:Earth palette token (reearth/sea/500) once it is added to utils/style.ts. */
  color: #00a2ea;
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
