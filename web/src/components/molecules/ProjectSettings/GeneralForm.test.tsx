import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, describe, vi } from "vitest";

import GeneralForm from "./GeneralForm";

describe("General form", () => {
  const user = userEvent.setup();

  const name = "name";
  const alias = "alias";
  const description = "description";

  const project = {
    id: "",
    name,
    description,
    alias,
    readme: "",
    license: "",
    scope: "PRIVATE" as const,
    assetPublic: false,
    requestRoles: [],
    token: "",
  };
  const hasUpdateRight = true;
  const onProjectUpdate = () => {
    return new Promise<void>(resolve => {
      setTimeout(() => {
        resolve();
      }, 100);
    });
  };
  const onProjectAliasCheck = () => {
    return Promise.resolve(true);
  };

  test("Name, alias, and description are visible successfully", async () => {
    render(
      <GeneralForm
        project={project}
        hasUpdateRight={hasUpdateRight}
        onProjectUpdate={onProjectUpdate}
        onProjectAliasCheck={onProjectAliasCheck}
      />,
    );

    expect(screen.getByLabelText("Project name")).toBeVisible();
    expect(screen.getByLabelText("Project name")).toHaveValue(name);
    expect(screen.getByLabelText("Project alias")).toBeVisible();
    expect(screen.getByLabelText("Project alias")).toHaveValue(alias);
    expect(screen.getByLabelText("About")).toBeVisible();
    expect(screen.getByLabelText("About")).toHaveValue(description);
  });

  test("Save button is toggled and alias check is called successfully", async () => {
    const onProjectAliasCheckMock = vi.fn(onProjectAliasCheck);

    render(
      <GeneralForm
        project={project}
        hasUpdateRight={hasUpdateRight}
        onProjectUpdate={onProjectUpdate}
        onProjectAliasCheck={onProjectAliasCheckMock}
      />,
    );

    const saveButton = screen.getByRole("button", { name: "Save Changes" });
    const nameInput = screen.getByLabelText("Project name");
    const aliasInput = screen.getByLabelText("Project alias");
    const descriptionInput = screen.getByLabelText("About");
    expect(saveButton).toBeDisabled();

    await user.type(nameInput, "new");
    await expect.poll(() => saveButton).toBeEnabled();

    await user.clear(nameInput);
    await user.type(nameInput, name);
    await expect.poll(() => saveButton).toBeDisabled();
    await expect.poll(() => onProjectAliasCheckMock).toHaveBeenCalledTimes(0);

    await user.type(aliasInput, "new");
    await expect.poll(() => onProjectAliasCheckMock).toHaveBeenCalledTimes(1);
    await expect.poll(() => saveButton).toBeEnabled();

    await user.clear(aliasInput);
    await user.type(aliasInput, alias);
    await expect.poll(() => saveButton).toBeDisabled();
    await expect.poll(() => onProjectAliasCheckMock).toHaveBeenCalledTimes(1);

    await user.type(descriptionInput, "new");
    await expect.poll(() => saveButton).toBeEnabled();

    await user.clear(descriptionInput);
    await user.type(descriptionInput, description);
    await expect.poll(() => saveButton).toBeDisabled();
    await expect.poll(() => onProjectAliasCheckMock).toHaveBeenCalledTimes(1);
  });

  test("Update event is called successfully", async () => {
    // Resolved manually so the transient loading state can't slip between polls on a slow runner
    let resolveUpdate: () => void = () => {};
    const onProjectUpdateMock = vi.fn(
      () =>
        new Promise<void>(resolve => {
          resolveUpdate = resolve;
        }),
    );

    render(
      <GeneralForm
        project={project}
        hasUpdateRight={hasUpdateRight}
        onProjectUpdate={onProjectUpdateMock}
        onProjectAliasCheck={onProjectAliasCheck}
      />,
    );

    const saveButton = screen.getByRole("button", { name: "Save Changes" });

    await user.type(screen.getByLabelText("Project name"), "new");
    await user.type(screen.getByLabelText("Project alias"), "new");
    await user.type(screen.getByLabelText("About"), "new");
    await expect.poll(() => saveButton).toBeEnabled();
    await user.click(saveButton);
    await expect.poll(() => screen.getByLabelText("loading")).toBeVisible();
    expect(saveButton).toBeDisabled();
    expect(onProjectUpdateMock).toHaveBeenCalledWith(
      `${name}new`,
      `${alias}new`,
      `${description}new`,
    );
    resolveUpdate();
    await expect.poll(() => screen.queryByLabelText("loading")).not.toBeInTheDocument();
    expect(saveButton).toBeDisabled();
  });

  test("Save button enabled when update fails", async () => {
    const onProjectUpdateFail = () => {
      return new Promise<void>((_, reject) => {
        setTimeout(() => {
          reject();
        }, 100);
      });
    };

    render(
      <GeneralForm
        project={project}
        hasUpdateRight={hasUpdateRight}
        onProjectUpdate={onProjectUpdateFail}
        onProjectAliasCheck={onProjectAliasCheck}
      />,
    );

    const saveButton = screen.getByRole("button", { name: "Save Changes" });
    await user.type(screen.getByLabelText("Project name"), "new");
    await expect.poll(() => saveButton).toBeEnabled();
    await user.click(saveButton);
    expect(saveButton).toBeDisabled();
    await expect.poll(() => saveButton).toBeEnabled();
  });

  test("Validate works successfully", async () => {
    render(
      <GeneralForm
        project={project}
        hasUpdateRight={hasUpdateRight}
        onProjectUpdate={onProjectUpdate}
        onProjectAliasCheck={onProjectAliasCheck}
      />,
    );

    const saveButton = screen.getByRole("button", { name: "Save Changes" });
    const nameInput = screen.getByLabelText("Project name");
    const aliasInput = screen.getByLabelText("Project alias");

    await user.clear(nameInput);
    await expect.poll(() => nameInput).toBeInvalid();
    expect(saveButton).toBeDisabled();

    await user.type(nameInput, name);
    await expect.poll(() => nameInput).toBeValid();

    await user.clear(aliasInput);
    await expect.poll(() => aliasInput).toBeInvalid();
    expect(saveButton).toBeDisabled();

    await user.type(aliasInput, alias);
    expect(aliasInput).toBeValid();
  });

  test("Description is limited by rune count, not UTF-16 length", async () => {
    const onProjectUpdateMock = vi.fn(onProjectUpdate);

    render(
      <GeneralForm
        project={{ ...project, description: "" }}
        hasUpdateRight={hasUpdateRight}
        onProjectUpdate={onProjectUpdateMock}
        onProjectAliasCheck={onProjectAliasCheck}
      />,
    );

    const descriptionInput = screen.getByLabelText("About");
    const saveButton = screen.getByRole("button", { name: "Save Changes" });

    // each emoji is one rune but two UTF-16 code units
    await user.click(descriptionInput);
    await user.paste("👍".repeat(500));
    await expect.poll(() => saveButton).toBeEnabled();
    expect(descriptionInput).toBeValid();

    await user.paste("a");
    await expect.poll(() => descriptionInput).toBeInvalid();
    expect(saveButton).toBeDisabled();
    expect(onProjectUpdateMock).not.toHaveBeenCalled();
  });

  // projects created through the Integration API can carry a longer description
  test("An unchanged description over the limit does not block saving other fields", async () => {
    const onProjectUpdateMock = vi.fn(onProjectUpdate);
    const longDescription = "a".repeat(600);

    render(
      <GeneralForm
        project={{ ...project, description: longDescription }}
        hasUpdateRight={hasUpdateRight}
        onProjectUpdate={onProjectUpdateMock}
        onProjectAliasCheck={onProjectAliasCheck}
      />,
    );

    const descriptionInput = screen.getByLabelText("About");
    const saveButton = screen.getByRole("button", { name: "Save Changes" });

    await user.type(screen.getByLabelText("Project name"), "new");
    await expect.poll(() => saveButton).toBeEnabled();
    expect(descriptionInput).toBeValid();

    await user.click(saveButton);
    expect(onProjectUpdateMock).toHaveBeenCalledWith(`${name}new`, alias, longDescription);
  });

  test("All Inputs are disabled according to user right successfully", async () => {
    render(
      <GeneralForm
        project={project}
        hasUpdateRight={false}
        onProjectUpdate={onProjectUpdate}
        onProjectAliasCheck={onProjectAliasCheck}
      />,
    );

    expect(screen.getByLabelText("Project name")).toBeDisabled();
    expect(screen.getByLabelText("Project alias")).toBeDisabled();
    expect(screen.getByLabelText("About")).toBeDisabled();
  });
});
