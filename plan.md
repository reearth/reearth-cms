# Cesium ion logo on asset preview: no change

## Findings

- The preview does not use Cesium ion by default.
  - Imagery comes from `tiles.reearth.land`. `imageryGet` always returns at least one provider, so Cesium never falls back to ion imagery.
  - Terrain is the ellipsoid or Re:Earth Terrain.
  - No `Ion.defaultAccessToken` is set.
- The only ion path is opt-in: a workspace can add `CESIUM_ION` terrain with its own asset ID and token (`cesiumIonGet` in `web/src/components/atoms/ResiumViewer/provider.ts`).
- The logo is CesiumJS's built-in default credit (`CreditDisplay.cesiumCredit`, which renders `ion-credit.png`).
- "Data attribution" lists the Google, Black Marble and Re:Earth Terrain lightbox credits.

## Decision

Keep the logo, because users may use the viewer with their own Cesium ion token. No code change.

## If this is revisited

`CreditDisplay.cesiumCredit = undefined` hides the logo globally. Don't do this unconditionally: it would also suppress the ion server's own logo credit (`CreditDisplay.js:588`) for workspaces using `CESIUM_ION` terrain. Gate it on whether `CESIUM_ION` terrain is enabled.
