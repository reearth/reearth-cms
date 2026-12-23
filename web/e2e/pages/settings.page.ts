// e2e/pages/settings.page.ts
import { expect } from "@reearth-cms/e2e/fixtures/test";
import type { Locator, Request } from "@reearth-cms/e2e/fixtures/test";

import { BasePage } from "./base.page";

type UrlProps = { name: string; url: string; image: string };
type CesiumProps = UrlProps & { cesiumIonAssetId: string; cesiumIonAccessToken: string };
type ResourceList<P> = {
  resources: ({ id: string; type: string; props?: P | null } | null)[] | null;
  enabled?: boolean | null;
  selectedResource?: string | null;
};
type SettingsSnapshot = {
  tiles?: ResourceList<UrlProps> | null;
  terrains?: ResourceList<CesiumProps> | null;
};

const URL_PROPS = "name url image";
const CESIUM_PROPS = `${URL_PROPS} cesiumIonAssetId cesiumIonAccessToken`;

export class SettingsPage extends BasePage {
  /**
   * Waits for the app's next GraphQL request that carries an Authorization header. Start it
   * before the navigation that loads the app, and pass the request to emptyWorkspaceSettings.
   */
  waitForAuthorizedGraphQL(): Promise<Request> {
    return this.page.waitForRequest(
      req =>
        req.method() === "POST" &&
        req.url().includes("/graphql") &&
        !!req.headers()["authorization"],
      { timeout: 30_000 },
    );
  }

  /**
   * Clears the current workspace's tiles and terrains through the API and returns a function
   * that puts the previous settings back. CMS has one workspace, shared by every test and,
   * locally, by the developer, so tests start from an empty list and restore it afterwards
   * rather than leaving their tiles and terrains behind.
   */
  async emptyWorkspaceSettings(appRequest: Request): Promise<() => Promise<void>> {
    await expect(this.page).toHaveURL(/\/workspace\/[^/?#]+/);
    const workspaceId = this.page.url().match(/\/workspace\/([^/?#]+)/)?.[1] as string;
    const endpoint = appRequest.url();
    const authorization = appRequest.headers()["authorization"];
    const gql = async <T>(query: string, variables: Record<string, unknown>): Promise<T> => {
      const resp = await this.page.request.post(endpoint, {
        data: { query, variables },
        headers: { Authorization: authorization, "Content-Type": "application/json" },
      });
      const body = await resp.json();
      if (!resp.ok() || body.errors) {
        throw new Error(`GraphQL HTTP ${resp.status()}: ${JSON.stringify(body.errors ?? body)}`);
      }
      return body.data as T;
    };
    const update = (tiles: unknown, terrains: unknown) =>
      gql(
        `mutation E2EUpdateWorkspaceSettings(
          $id: ID!
          $tiles: ResourcesListInput
          $terrains: ResourcesListInput
        ) {
          updateWorkspaceSettings(input: { id: $id, tiles: $tiles, terrains: $terrains }) {
            workspaceSettings { id }
          }
        }`,
        { id: workspaceId, tiles, terrains },
      );

    const { node } = await gql<{ node: SettingsSnapshot | null }>(
      `query E2EWorkspaceSettings($id: ID!) {
        node(id: $id, type: WorkspaceSettings) {
          ... on WorkspaceSettings {
            tiles {
              resources { ... on TileResource { id type props { ${URL_PROPS} } } }
              enabled
              selectedResource
            }
            terrains {
              resources { ... on TerrainResource { id type props { ${CESIUM_PROPS} } } }
              enabled
              selectedResource
            }
          }
        }
      }`,
      { id: workspaceId },
    );
    await update({ resources: [] }, { resources: [], enabled: false });

    const resources = <P>(list: ResourceList<P> | null | undefined, key: "tile" | "terrain") =>
      (list?.resources ?? []).flatMap(r =>
        r ? [{ [key]: { id: r.id, type: r.type, props: r.props ?? undefined } }] : [],
      );
    return async () => {
      await update(
        {
          resources: resources(node?.tiles, "tile"),
          selectedResource: node?.tiles?.selectedResource ?? undefined,
          enabled: node?.tiles?.enabled ?? undefined,
        },
        {
          resources: resources(node?.terrains, "terrain"),
          selectedResource: node?.terrains?.selectedResource ?? undefined,
          enabled: node?.terrains?.enabled ?? false,
        },
      );
    };
  }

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
