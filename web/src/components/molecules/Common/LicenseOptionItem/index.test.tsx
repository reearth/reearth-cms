import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";

import LicenseOptionItem from ".";

const LABEL = "MIT License";
const DESCRIPTION = "Anyone can use, change, and share your work.";
const URL = "https://opensource.org/license/mit";

describe("LicenseOptionItem", () => {
  test("renders label, description and an external link", () => {
    render(<LicenseOptionItem label={LABEL} description={DESCRIPTION} url={URL} />);

    expect(screen.getByText(LABEL)).toBeInTheDocument();
    expect(screen.getByText(DESCRIPTION)).toBeInTheDocument();

    const link = screen.getByRole("link", { name: "Learn more" });
    expect(link).toHaveAttribute("href", URL);
    expect(link).toHaveAttribute("target", "_blank");
    expect(link).toHaveAttribute("rel", "noopener noreferrer");
  });

  test("clicking the link does not reach the parent click handler", async () => {
    const user = userEvent.setup();
    const onParentClick = vi.fn();

    render(
      <div onClick={onParentClick}>
        <LicenseOptionItem label={LABEL} description={DESCRIPTION} url={URL} />
      </div>,
    );

    await user.click(screen.getByRole("link", { name: "Learn more" }));
    expect(onParentClick).not.toHaveBeenCalled();
  });

  test("renders no link without a url", () => {
    render(<LicenseOptionItem label={LABEL} description={DESCRIPTION} />);

    expect(screen.queryByRole("link")).not.toBeInTheDocument();
  });
});
