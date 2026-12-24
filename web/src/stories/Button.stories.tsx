import type { Meta, StoryObj } from "@storybook/react";

import Button from "@reearth-cms/components/atoms/Button";
import Icon from "@reearth-cms/components/atoms/Icon";
import { useT } from "@reearth-cms/i18n";

type TranslatedProps = {
  text: string;
};

// Shows `children` through i18n, to check the language switch in the toolbar.
const Translated: React.FC<TranslatedProps> = ({ text }) => {
  const t = useT();
  return t(text);
};

const meta = {
  title: "reearth-cms/Button",
  component: Button,
  tags: ["autodocs"],
  render: ({ children, ...args }) => (
    <Button {...args}>
      <Translated text={String(children)} />
    </Button>
  ),
  argTypes: {
    type: {
      control: { type: "select" },
      options: ["default", "primary", "secondary", "link"],
    },
    danger: {
      control: { type: "boolean" },
    },
    disabled: {
      control: { type: "boolean" },
    },
  },
} satisfies Meta<typeof Button>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Default: Story = {
  args: {
    children: "New Project",
    type: "default",
    danger: false,
    disabled: false,
  },
};

export const IconButton: Story = {
  args: {
    children: "New Project",
    type: "default",
    danger: false,
    disabled: false,
    icon: <Icon icon="plus" />,
  },
};
