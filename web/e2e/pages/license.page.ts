// e2e/pages/license.page.ts
import { expect } from "@reearth-cms/e2e/fixtures/test";
import type { Locator } from "@reearth-cms/e2e/fixtures/test";

import { BasePage } from "./base.page";

/** Page object for the project License page. */
export class LicensePage extends BasePage {
  // Sidebar menu item
  get menuItem(): Locator {
    return this.getByRole("menuitem", { name: "License" });
  }

  get subtitle(): Locator {
    return this.getByText(
      "License defines whether others can legally use and share your project & data",
    );
  }

  // Header buttons
  get editButton(): Locator {
    return this.getByRole("button", { name: "edit Edit", exact: true });
  }
  get saveChangesButton(): Locator {
    return this.getByRole("button", { name: "save Save Changes", exact: true });
  }

  // Markdown editor
  get editTab(): Locator {
    return this.getByRole("tab", { name: "Edit", exact: true });
  }
  get previewTab(): Locator {
    return this.getByRole("tab", { name: "Preview", exact: true });
  }
  get markdownTextarea(): Locator {
    return this.getByRole("tabpanel").getByRole("textbox");
  }
  get previewPanel(): Locator {
    return this.getByRole("tabpanel");
  }

  // License template dropdown
  get chooseLicenseTemplateButton(): Locator {
    return this.getByRole("button", { name: "copyright Choose a license template", exact: true });
  }
  licenseTemplateMenuItem(label: string): Locator {
    return this.getByRole("menuitem").filter({ hasText: label });
  }

  /** Rendered markdown shown when the page is not in edit mode. */
  get renderedContent(): Locator {
    // The app layout nests two <main> elements; the inner one holds the page content.
    return this.getByRole("main").getByRole("main");
  }

  // ========== Action Methods ==========

  async gotoLicense(): Promise<void> {
    await this.menuItem.click();
    await expect(this.subtitle).toBeVisible();
  }

  async startEditing(): Promise<void> {
    await this.editButton.click();
    await expect(this.markdownTextarea).toBeVisible();
  }

  async fillMarkdown(content: string): Promise<void> {
    await this.editTab.click();
    await this.markdownTextarea.fill(content);
    await expect(this.markdownTextarea).toHaveValue(content);
  }

  async chooseLicenseTemplate(label: string): Promise<void> {
    await this.chooseLicenseTemplateButton.click();
    await this.licenseTemplateMenuItem(label).click();
  }

  async save(): Promise<void> {
    await this.clickAndExpectSuccess(this.saveChangesButton);
    await expect(this.editButton).toBeVisible();
  }
}
