import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";

import { getLicenseContent } from "@reearth-cms/data/license";

import MarkdownComponent from ".";

const openTemplateMenu = async (user: ReturnType<typeof userEvent.setup>): Promise<void> => {
  await user.click(screen.getByRole("button", { name: /Choose a license template/ }));
};

describe("MarkdownComponent license template menu", () => {
  test("shows license groups", async () => {
    const user = userEvent.setup();
    render(<MarkdownComponent needsTemplate activeTab="edit" />);

    await openTemplateMenu(user);

    expect(await screen.findByText("Open — Free to use")).toBeInTheDocument();
    expect(screen.getByText("Share-alike — Derivatives stay open")).toBeInTheDocument();
    expect(screen.getByText("Limited use")).toBeInTheDocument();
  });

  test("choosing a license passes its content", async () => {
    const user = userEvent.setup();
    const onChooseLicenseTemplate = vi.fn();
    render(
      <MarkdownComponent
        needsTemplate
        activeTab="edit"
        onChooseLicenseTemplate={onChooseLicenseTemplate}
      />,
    );

    await openTemplateMenu(user);
    await user.click(await screen.findByText("MIT License"));

    expect(onChooseLicenseTemplate).toHaveBeenCalledWith(getLicenseContent("mit"));
  });

  test("clicking a license link does not choose it", async () => {
    const user = userEvent.setup();
    const onChooseLicenseTemplate = vi.fn();
    render(
      <MarkdownComponent
        needsTemplate
        activeTab="edit"
        onChooseLicenseTemplate={onChooseLicenseTemplate}
      />,
    );

    await openTemplateMenu(user);
    const mitItem = (await screen.findByText("MIT License")).closest("li");
    if (!mitItem) throw new Error("MIT License menu item not found");
    await user.click(within(mitItem).getByRole("link", { name: "Learn more" }));

    expect(onChooseLicenseTemplate).not.toHaveBeenCalled();
  });
});
