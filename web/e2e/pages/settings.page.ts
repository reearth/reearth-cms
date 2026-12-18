// e2e/pages/settings.page.ts
import type { Locator } from "@reearth-cms/e2e/fixtures/test";

import { BasePage } from "./base.page";

export class SettingsPage extends BasePage {
  // Navigation
  get settingsMenuItem(): Locator {
    return this.getByText("Settings").first();
  }
  get homeMenuItem(): Locator {
    return this.getByText("Home");
  }

  // Tiles management
  get addNewTilesButton(): Locator {
    return this.getByRole("button", { name: "plus Add new Tiles option" });
  }
  // Opens the antd Select dropdown in the tile/terrain modal (single select per modal)
  get typeSelect(): Locator {
    return this.formElement.locator(".ant-select-selector").first();
  }
  // Dropdown options are matched by their title attribute
  get openStreetMapTileOption(): Locator {
    return this.getByTitle("OpenStreetMap");
  }
  get urlTileOption(): Locator {
    return this.getByTitle("URL", { exact: true });
  }

  // Terrain management
  get terrainSwitch(): Locator {
    return this.getByRole("switch");
  }
  get addTerrainButton(): Locator {
    return this.getByRole("button", { name: "plus Add new Terrain option" });
  }
  get reearthTerrainOption(): Locator {
    return this.getByTitle("Re:Earth Terrain");
  }
  get cesiumIonOption(): Locator {
    return this.getByTitle("Cesium Ion");
  }

  // Form inputs
  get nameInput(): Locator {
    return this.getByLabel("Name");
  }
  get urlInput(): Locator {
    return this.getByLabel("URL").first();
  }
  get imageUrlInput(): Locator {
    return this.getByLabel("Image URL");
  }
  get terrainAssetIdInput(): Locator {
    return this.getByLabel("Terrain Cesium Ion asset ID");
  }
  get terrainAccessTokenInput(): Locator {
    return this.getByLabel("Terrain Cesium Ion access");
  }
  get terrainUrlInput(): Locator {
    return this.getByLabel("Terrain URL");
  }

  // Card elements
  cardByIndex(index: number): Locator {
    return this.locator(".ant-card").nth(index);
  }
  get cardMetaAvatarImage(): Locator {
    return this.locator(".ant-card-body .ant-card-meta-avatar > img");
  }
  grabbableInCard(cardIndex: number): Locator {
    return this.cardByIndex(cardIndex).locator(".grabbable");
  }

  // Action buttons in cards
  get editCardButton(): Locator {
    return this.locator("div:last-child > .ant-card-actions > li:nth-child(2) > span > .anticon");
  }
  get deleteCardButton(): Locator {
    return this.locator("div:last-child > .ant-card-actions > li:nth-child(1) > span > .anticon");
  }
  get editIconButton(): Locator {
    return this.getByLabel("edit").locator("svg");
  }
  get deleteIconButton(): Locator {
    return this.getByLabel("delete").locator("svg");
  }

  // Common form elements
  get closeButton(): Locator {
    return this.getByLabel("Close", { exact: true }).first();
  }
  get okButton(): Locator {
    return this.getByRole("button", { name: "OK" });
  }
  get saveButton(): Locator {
    return this.getByRole("button", { name: "Save" });
  }
  get formElement(): Locator {
    return this.locator("form");
  }

  // Text elements
  textByName(text: string, exact = false): Locator {
    return this.getByText(text, { exact });
  }

  // URL input (different from general textbox)
  get urlTextbox(): Locator {
    return this.getByLabel("URL", { exact: true });
  }

  get rootElement(): Locator {
    return this.locator("#root");
  }
}
