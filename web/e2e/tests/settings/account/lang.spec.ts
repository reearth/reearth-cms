import { isCI } from "@reearth-cms/e2e/config/config";
import { expect, test } from "@reearth-cms/e2e/fixtures/test";

test("@smoke Language updating has succeeded", async ({ reearth, settingsPage }) => {
  // A local backend doesn't save the account language, so the UI never switches.
  test.skip(!isCI, "This test runs only in CI environment");
  await reearth.goto("/", { waitUntil: "domcontentloaded" });
  await settingsPage.accountText.click();
  let originalLanguage = await settingsPage.currentLanguageText.innerText();
  await settingsPage.currentLanguageText.click();
  if (originalLanguage === "Auto" || originalLanguage === "English") {
    await settingsPage.languageOptionJapanese.click();
    await settingsPage.clickAndExpectSuccess(settingsPage.formSaveButton);
    await expect(settingsPage.rootElement).toContainText("ホーム");
    await settingsPage.japaneseFirstText.click();
  } else {
    await settingsPage.languageOptionEnglish.click();
    await settingsPage.clickAndExpectSuccess(settingsPage.formSaveButton);
    await expect(settingsPage.rootElement).toContainText("Home");
    await settingsPage.englishFirstText.click();
  }
  if (originalLanguage === "Auto") {
    originalLanguage = "自動";
  } else if (originalLanguage === "自動") {
    originalLanguage = "Auto";
  }
  await settingsPage.languageOptionByTitle(originalLanguage).click();
  await settingsPage.clickAndExpectSuccess(settingsPage.formSaveButton);
});
