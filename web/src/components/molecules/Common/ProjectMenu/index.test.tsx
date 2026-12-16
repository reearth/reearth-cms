import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";

import { DATA_TEST_ID } from "@reearth-cms/test/utils";

import ProjectMenu from ".";

test("lists Projects first and navigates with its key", async () => {
  const user = userEvent.setup();
  const onNavigate = vi.fn();
  render(<ProjectMenu inlineCollapsed={false} onNavigate={onNavigate} />);

  const items = screen.getAllByRole("menuitem");
  expect(items[0]).toHaveTextContent("Projects");
  expect(items[1]).toHaveTextContent("Models");

  await user.click(screen.getByText("Projects"));

  expect(onNavigate).toHaveBeenCalledWith(expect.objectContaining({ key: "projects" }));
});

test("shows the renamed README and Project Settings items", () => {
  render(<ProjectMenu inlineCollapsed={false} onNavigate={vi.fn()} />);

  expect(screen.getByText("README")).toBeInTheDocument();
  expect(screen.getByTestId(DATA_TEST_ID.ProjectMenu__ProjectSettings)).toHaveTextContent(
    "Project Settings",
  );
});
