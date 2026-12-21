import { expect } from "@reearth-cms/e2e/fixtures/test";
import type { Page, Locator } from "@reearth-cms/e2e/fixtures/test";
import { createGraphQLClient } from "@reearth-cms/e2e/helpers/api.helper";
import type { GraphQLClient } from "@reearth-cms/e2e/helpers/api.helper";
import {
  clickAndExpectSuccess,
  closeNotification,
} from "@reearth-cms/e2e/helpers/notification.helper";

type Role =
  | "alert"
  | "alertdialog"
  | "application"
  | "article"
  | "banner"
  | "blockquote"
  | "button"
  | "caption"
  | "cell"
  | "checkbox"
  | "code"
  | "columnheader"
  | "combobox"
  | "complementary"
  | "contentinfo"
  | "definition"
  | "deletion"
  | "dialog"
  | "directory"
  | "document"
  | "emphasis"
  | "feed"
  | "figure"
  | "form"
  | "generic"
  | "grid"
  | "gridcell"
  | "group"
  | "heading"
  | "img"
  | "insertion"
  | "link"
  | "list"
  | "listbox"
  | "listitem"
  | "log"
  | "main"
  | "marquee"
  | "math"
  | "meter"
  | "menu"
  | "menubar"
  | "menuitem"
  | "menuitemcheckbox"
  | "menuitemradio"
  | "navigation"
  | "none"
  | "note"
  | "option"
  | "paragraph"
  | "presentation"
  | "progressbar"
  | "radio"
  | "radiogroup"
  | "region"
  | "row"
  | "rowgroup"
  | "rowheader"
  | "scrollbar"
  | "search"
  | "searchbox"
  | "separator"
  | "slider"
  | "spinbutton"
  | "status"
  | "strong"
  | "subscript"
  | "superscript"
  | "switch"
  | "tab"
  | "table"
  | "tablist"
  | "tabpanel"
  | "term"
  | "textbox"
  | "time"
  | "timer"
  | "toolbar"
  | "tooltip"
  | "tree"
  | "treegrid"
  | "treeitem";

export abstract class BasePage {
  protected page: Page;

  constructor(page: Page) {
    this.page = page;
  }

  async goto(url: string, options?: { waitUntil?: "domcontentloaded" | "load" | "networkidle" }) {
    await this.page.goto(url, options);
  }

  url() {
    return this.page.url();
  }

  /**
   * A GraphQL client authenticated as the logged-in user, for setting up or cleaning up data
   * without driving the UI. Reloads the current page to capture the app's credentials.
   */
  async graphQLClient(): Promise<GraphQLClient> {
    return createGraphQLClient(this.page);
  }

  async closeNotification(isSuccess = true) {
    await closeNotification(this.page, isSuccess);
  }

  async clickAndExpectSuccess(clickTarget: Locator, maxRetries = 2) {
    await clickAndExpectSuccess(this.page, clickTarget, maxRetries);
  }

  getByText(text: string | RegExp, options?: { exact?: boolean }): Locator {
    return this.page.getByText(text, options);
  }

  getByTitle(text: string | RegExp, options?: { exact?: boolean }): Locator {
    return this.page.getByTitle(text, options);
  }

  getByRole(role: Role, options?: { name?: string | RegExp; exact?: boolean }): Locator {
    return this.page.getByRole(role, options);
  }

  getByTestId(testId: string | RegExp): Locator {
    return this.page.getByTestId(testId);
  }

  getByLabel(
    text: string | RegExp,
    options?:
      | {
          exact?: boolean | undefined;
        }
      | undefined,
  ): Locator {
    return this.page.getByLabel(text, options);
  }

  getByPlaceholder(placeholder: string): Locator {
    return this.page.getByPlaceholder(placeholder);
  }

  locator(selector: string): Locator {
    return this.page.locator(selector);
  }

  getCurrentItemId(): string {
    const url = this.page.url();
    return url.split("/").at(-1) as string;
  }

  async keypress(key: string, delay?: number): Promise<void> {
    await this.page.keyboard.press(key, { delay });
  }

  /**
   * Enters `content`, the complete final text, into an empty Monaco editor.
   *
   * The text is pasted (a synthetic `paste` event on the focused editor) rather than typed:
   * typed key by key, Monaco's auto-closing brackets and quotes and its auto-indent race the
   * keystrokes and can scramble the JSON (e.g. `"t}pe"`). A paste is inserted as-is.
   */
  async typeInMonacoEditor(editor: Locator, content: string): Promise<void> {
    await editor.click();
    await this.page.locator(".monaco-editor.focused").waitFor({ state: "visible" });
    await this.page.evaluate(text => {
      const data = new DataTransfer();
      data.setData("text/plain", text);
      document.activeElement?.dispatchEvent(
        new ClipboardEvent("paste", { clipboardData: data, bubbles: true, cancelable: true }),
      );
    }, content);
    const normalize = (text: string | null) => (text ?? "").replace(/\s+/g, "");
    await expect.poll(async () => normalize(await editor.textContent())).toBe(normalize(content));
    await this.page.locator(".suggest-widget.visible").waitFor({ state: "hidden" });
  }
}
