import type { ApolloLink } from "@apollo/client";

import { getAuthInfo } from "./authInfo";
import type { AuthInfo } from "./authInfo";
import { configureCognito } from "./aws";
import { configureFirebase } from "./firebase";

export { getAuthInfo, getSignInCallbackUrl, logInToTenant, logOutFromTenant } from "./authInfo";

export type Config = {
  api: string;
  logoUrl?: string;
  coverImageUrl?: string;
  tilesUrl?: string;
  terrainUrl?: string;
  tilesToken?: string;
  multiTenant?: Record<string, AuthInfo>;
  dashboardBaseUrl?: string;
  visualizerBaseUrl?: string;
  flowBaseUrl?: string;
  cookiePolicyUrl?: string | null;
  // Dev server only (REEARTH_CMS_FAKE_SAAS=true): fake team workspaces with each role, fake
  // creators and SaaS-only links, for manual testing against the mock accounts backend.
  fakeSaas?: boolean;
} & AuthInfo;

const env = import.meta.env;

export const defaultConfig: Config = {
  api: env.REEARTH_CMS_API || "/api",
  oidcAuthority: env.REEARTH_CMS_OIDC_AUTHORITY,
  oidcClientId: env.REEARTH_CMS_OIDC_CLIENT_ID,
  oidcScope: env.REEARTH_CMS_OIDC_SCOPE,
  oidcAudience: env.REEARTH_CMS_OIDC_AUDIENCE,
  oidcTokenType: env.REEARTH_CMS_OIDC_TOKEN_TYPE,
  auth0Audience: env.REEARTH_CMS_AUTH0_AUDIENCE,
  auth0Domain: env.REEARTH_CMS_AUTH0_DOMAIN,
  auth0ClientId: env.REEARTH_CMS_AUTH0_CLIENT_ID,
  authProvider: env.REEARTH_CMS_AUTH_PROVIDER || "auth0",
  logoUrl: env.REEARTH_CMS_LOGO_URL,
  coverImageUrl: env.REEARTH_CMS_COVER_URL,
  tilesUrl: env.REEARTH_CMS_TILES_URL || "https://tiles.reearth.land",
  terrainUrl: env.REEARTH_CMS_TERRAIN_URL || "https://terrain.reearth.land",
  tilesToken: env.REEARTH_CMS_TILES_TOKEN || "",
  firebase: {
    firebaseApiKey: env.REEARTH_CMS_FIREBASE_API_KEY,
    firebaseAuthDomain: env.REEARTH_CMS_FIREBASE_AUTH_DOMAIN,
    firebaseProjectId: env.REEARTH_CMS_FIREBASE_PROJECT_ID,
    firebaseStorageBucket: env.REEARTH_CMS_FIREBASE_STORAGE_BUCKET,
    firebaseMessagingSenderId: env.REEARTH_CMS_FIREBASE_MESSAGING_SENDER_ID,
    firebaseAppId: env.REEARTH_CMS_FIREBASE_APP_ID,
  },
  dashboardBaseUrl: env.REEARTH_CMS_DASHBOARD_BASE_URL,
  visualizerBaseUrl: env.REEARTH_CMS_VISUALIZER_BASE_URL,
  flowBaseUrl: env.REEARTH_CMS_FLOW_BASE_URL,
  cookiePolicyUrl: env.REEARTH_CMS_COOKIE_POLICY_URL,
};

export default async function loadConfig() {
  if (window.REEARTH_CONFIG) return;
  window.REEARTH_CONFIG = defaultConfig;
  window.REEARTH_CONFIG = {
    ...defaultConfig,
    ...(await (await fetch("/reearth_config.json")).json()),
  };

  if (import.meta.env.DEV && window.REEARTH_CONFIG?.fakeSaas) {
    const { FakeSaas } = await import("@reearth-cms/gql/fakeSaas");
    FakeSaas.enable();
  }

  const authInfo = getAuthInfo(window.REEARTH_CONFIG);
  if (authInfo?.authProvider === "cognito") configureCognito(authInfo.cognito ?? authInfo);
  if (authInfo?.authProvider === "firebase") configureFirebase(authInfo.firebase ?? authInfo);
}

export function config(): Config | undefined {
  return window.REEARTH_CONFIG;
}

export function e2eAccessToken(): string | undefined {
  return window.REEARTH_E2E_ACCESS_TOKEN;
}

declare global {
  // eslint-disable-next-line @typescript-eslint/consistent-type-definitions
  interface Window {
    REEARTH_CONFIG?: Config;
    REEARTH_E2E_ACCESS_TOKEN?: string;
    REEARTH_FAKE_SAAS_LINK?: ApolloLink;
  }
}
