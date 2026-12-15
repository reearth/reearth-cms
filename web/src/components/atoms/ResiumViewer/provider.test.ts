import { Credit, CesiumTerrainProvider, CreditDisplay } from "cesium";
import { test, expect, describe, vi, afterEach } from "vitest";

import type { TerrainResource } from "@reearth-cms/components/molecules/Workspace/types";

import { imageryGet, syncIonLogoCredit, terrainGet } from "./provider";

const DEFAULT_CESIUM_CREDIT = CreditDisplay.cesiumCredit;

afterEach(() => {
  vi.restoreAllMocks();
  CreditDisplay.cesiumCredit = DEFAULT_CESIUM_CREDIT;
});

const terrainResource = (
  type: TerrainResource["type"],
  cesiumIonAccessToken: string,
): TerrainResource => ({
  id: "terrain",
  type,
  props: { name: "", url: "", image: "", cesiumIonAssetId: "", cesiumIonAccessToken },
});

describe("syncIonLogoCredit", () => {
  test.each<{ name: string; terrains: TerrainResource[] }>([
    { name: "no terrains", terrains: [] },
    { name: "Re:Earth Terrain only", terrains: [terrainResource("REEARTH_TERRAIN", "")] },
    { name: "Cesium ion terrain without token", terrains: [terrainResource("CESIUM_ION", "")] },
  ])("hides the ion logo with $name", ({ terrains }) => {
    syncIonLogoCredit(terrains);

    expect(CreditDisplay.cesiumCredit).toBeUndefined();
  });

  test("shows the ion logo with Cesium ion terrain and token", () => {
    syncIonLogoCredit([terrainResource("CESIUM_ION", "token")]);

    expect(CreditDisplay.cesiumCredit.html).toContain("ion-credit.png");
  });
});

describe("terrainGet", () => {
  test("uses Re:Earth terrain credit for Re:Earth Terrain", async () => {
    const fromUrl = vi
      .spyOn(CesiumTerrainProvider, "fromUrl")
      .mockResolvedValue({} as CesiumTerrainProvider);
    const terrainProvider = terrainGet([
      {
        id: "terrain-1",
        type: "REEARTH_TERRAIN",
        props: {
          name: "",
          url: "",
          image: "",
          cesiumIonAssetId: "",
          cesiumIonAccessToken: "",
        },
      },
    ]).find(provider => provider.name === "Re:Earth Terrain");

    await (terrainProvider?.creationCommand as unknown as () => Promise<CesiumTerrainProvider>)();

    const [, options] = fromUrl.mock.calls[0];

    expect(options?.credit).toBeInstanceOf(Credit);
    expect((options?.credit as Credit).html).toBe(
      "Re:Earth Terrain, Mapterhorn, EGM2008 (NGA), Protomaps, OpenStreetMap",
    );
  });
});

describe("imageryGet", () => {
  test("uses Black Marble credit for Earth at night", () => {
    const [provider] = imageryGet([
      {
        id: "earth-at-night",
        type: "EARTH_AT_NIGHT",
        props: { name: "", url: "", image: "" },
      },
    ]);

    const imageryProvider = (
      provider.creationCommand as unknown as () => { credit?: { html?: string } }
    )();

    expect(imageryProvider.credit?.html).toContain("Black Marble");
    expect(imageryProvider.credit?.html).not.toContain("Google");
  });
});
