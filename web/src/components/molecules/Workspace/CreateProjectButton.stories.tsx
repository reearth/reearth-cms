import type { Meta, StoryObj } from "@storybook/react";
import { fn, userEvent, within } from "storybook/test";

import CreateProjectButton from "./CreateProjectButton";

const meta = {
  component: CreateProjectButton,
  args: {
    onProjectCreate: fn(),
    onProjectAliasCheck: fn(async () => true),
  },
  parameters: {
    controls: { disable: true },
  },
  // Hover so the tooltip shows without moving the mouse over it.
  play: async ({ canvasElement }) => {
    await userEvent.hover(within(canvasElement).getByRole("button"));
  },
} satisfies Meta<typeof CreateProjectButton>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Reader: Story = {
  args: { role: "READER", hasCreateRight: false },
};

export const Owner: Story = {
  args: { role: "OWNER", hasCreateRight: true },
};
