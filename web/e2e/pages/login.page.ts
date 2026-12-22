// e2e/pages/login.page.ts
import type { Locator, Page } from "@reearth-cms/e2e/fixtures/test";
import { DATA_TEST_ID } from "@reearth-cms/test/data";

export class LoginPage {
  // Custom login form elements
  emailInput: Locator;
  passwordInput: Locator;
  loginButton: Locator;

  // Auth0 login form elements
  auth0EmailInput: Locator;
  auth0PasswordInput: Locator;
  auth0ContinueButton: Locator;
  auth0SkipPasskeyButton: Locator;

  // User menu elements (for logout)
  userMenuLink: Locator;
  logoutButton: Locator;

  constructor(private page: Page) {
    // Custom login form
    this.emailInput = this.page.getByPlaceholder("username/email");
    this.passwordInput = this.page.getByPlaceholder("your password");
    this.loginButton = this.page.getByText("LOG IN");

    // Auth0 login form
    this.auth0EmailInput = this.page.getByLabel("Email address");
    this.auth0PasswordInput = this.page.getByLabel("Password").first();
    this.auth0ContinueButton = this.page.getByRole("button", { name: "Continue", exact: true });
    this.auth0SkipPasskeyButton = this.page.getByRole("button", {
      name: "Continue without passkeys",
    });

    // User menu
    this.userMenuLink = this.page.getByTestId(DATA_TEST_ID.Header__AccountTrigger);
    this.logoutButton = this.page.getByTestId(DATA_TEST_ID.Header__AccountMenu__Logout);
  }

  async login(email: string, password: string) {
    await this.emailInput.click();
    await this.emailInput.fill(email);
    await this.passwordInput.click();
    await this.passwordInput.fill(password);
    await this.loginButton.click();
  }

  async loginWithAuth0(email: string, password: string) {
    await this.auth0EmailInput.click();
    await this.auth0EmailInput.fill(email);
    await this.auth0ContinueButton.click();
    await this.auth0PasswordInput.click();
    await this.auth0PasswordInput.fill(password);
    await this.auth0ContinueButton.click();

    // Handle optional passkey prompt
    if (await this.auth0SkipPasskeyButton.isVisible()) {
      await this.auth0SkipPasskeyButton.click();
    }
  }
}
