/// <reference types="vite/client" />
/// <reference types="vitest" />

import { execSync } from "child_process";
import { readFileSync } from "fs";
import { resolve } from "path";

import yaml from "@rollup/plugin-yaml";
import react from "@vitejs/plugin-react";
import { readEnv } from "read-env";
import { defineConfig, loadEnv } from "vite";
import type { Plugin } from "vite";
import cesium from "vite-plugin-cesium";
import { configDefaults } from "vitest/config";

import pkg from "./package.json";

let commitHash = "";
try {
  commitHash = execSync("git rev-parse HEAD").toString().trimEnd();
} catch {
  // noop
}

const cesiumPackageJson = JSON.parse(
  readFileSync(resolve(__dirname, "node_modules", "cesium", "package.json"), "utf-8"),
);

export default defineConfig({
  server: {
    port: 3000,
    open: true,
    host: "127.0.0.1",
  },
  envPrefix: "REEARTH_CMS_",
  resolve: {
    tsconfigPaths: true,
  },
  define: {
    __APP_VERSION__: JSON.stringify(pkg.version),
    __REEARTH_COMMIT_HASH__: JSON.stringify(process.env.GITHUB_SHA || commitHash),
  },
  plugins: [
    react(),
    yaml(),
    cesium({ cesiumBaseUrl: `cesium-${cesiumPackageJson.version}/` }),
    serverHeaders(),
    config(),
    injectCommitHashMeta(process.env.GITHUB_SHA || commitHash),
    forbidDevOnlyModules(),
  ],
  css: {
    preprocessorOptions: {
      less: {
        javascriptEnabled: true,
      },
    },
  },
  test: {
    environment: "jsdom",
    // Node 25+ defines a global localStorage that shadows jsdom's in workers
    execArgv: process.allowedNodeEnvironmentFlags.has("--no-experimental-webstorage")
      ? ["--no-experimental-webstorage"]
      : [],
    setupFiles: "./src/test/setup.ts",
    exclude: [...configDefaults.exclude, "e2e/**/*"],
    testTimeout: 30 * 1000,
    coverage: {
      include: ["src/**/*.ts", "src/**/*.tsx"],
      exclude: [
        "src/**/*.d.ts",
        "src/**/*.stories.tsx",
        "src/gql/graphql-client-api.tsx",
        "src/test/**/*",
        "src/auth/CognitoAuth.ts",
        // Bootstrap/wiring only (router, providers); requires mocking the entire app shell to test.
        "src/App.tsx",
      ],
      reporter: ["text", "json", "lcov"],
    },
    alias: [
      { find: "@ant-design/pro-card", replacement: "@ant-design/pro-card/es/index.js" },
      { find: "@ant-design/pro-components", replacement: "@ant-design/pro-components/es/index.js" },
      {
        find: "@ant-design/pro-descriptions",
        replacement: "@ant-design/pro-descriptions/es/index.js",
      },
      { find: "@ant-design/pro-field", replacement: "@ant-design/pro-field/es/index.js" },
      { find: "@ant-design/pro-form", replacement: "@ant-design/pro-form/es/index.js" },
      { find: "@ant-design/pro-layout", replacement: "@ant-design/pro-layout/es/index.js" },
      { find: "@ant-design/pro-list", replacement: "@ant-design/pro-list/es/index.js" },
      { find: "@ant-design/pro-provider", replacement: "@ant-design/pro-provider/es/index.js" },
      { find: "@ant-design/pro-table", replacement: "@ant-design/pro-table/es/index.js" },
      { find: "@ant-design/pro-utils", replacement: "@ant-design/pro-utils/es/index.js" },
    ],
  },
});

function serverHeaders(): Plugin {
  return {
    name: "server-headers",
    configureServer(server) {
      server.middlewares.use((_req, res, next) => {
        res.setHeader("Service-Worker-Allowed", "/");
        next();
      });
    },
  };
}

function config(): Plugin {
  return {
    name: "reearth-config",
    async configureServer(server) {
      const envs = loadEnv(
        server.config.mode,
        server.config.envDir ?? process.cwd(),
        server.config.envPrefix,
      );
      const remoteReearthConfig = envs.REEARTH_WEB_CONFIG_URL
        ? await (await fetch(envs.REEARTH_WEB_CONFIG_URL)).json()
        : {};
      const configRes = JSON.stringify(
        {
          ...remoteReearthConfig,
          api: "http://localhost:8080/api",
          ...readEnv("REEARTH_CMS", {
            source: loadEnv(
              server.config.mode,
              server.config.envDir ?? process.cwd(),
              server.config.envPrefix,
            ),
          }),
          ...loadJSON("./reearth-config.json"),
        },
        null,
        2,
      );

      server.middlewares.use((req, res, next) => {
        if (req.method === "GET" && req.url === "/reearth_config.json") {
          res.statusCode = 200;
          res.setHeader("Content-Type", "application/json");
          res.write(configRes);
          res.end();
        } else {
          next();
        }
      });
    },
  };
}

function loadJSON(path: string): object {
  try {
    return JSON.parse(readFileSync(path, "utf8")) || {};
  } catch (_) {
    return {};
  }
}

function injectCommitHashMeta(commitHash: string): Plugin {
  const trimmedCommitHash = commitHash.slice(0, 7);
  return {
    name: "inject-commit-hash-meta",
    transformIndexHtml(html) {
      return html.replace(
        "</head>",
        `    <meta name="reearth-commit-hash" content="${trimmedCommitHash}" />\n  </head>`,
      );
    },
  };
}

// The fake SaaS mode (src/gql/fakeSaas) is dev-only: it's reached only through a dynamic import
// behind `import.meta.env.DEV`, which a production build drops. Fail the build if anything ever
// pulls it into the bundle anyway. Checked on the final chunks, since a module behind a dead
// branch may still be loaded before tree-shaking removes it.
function forbidDevOnlyModules(): Plugin {
  const devOnlyDir = resolve(__dirname, "src/gql/fakeSaas");
  return {
    name: "forbid-dev-only-modules",
    apply: "build",
    generateBundle(_, bundle) {
      for (const output of Object.values(bundle)) {
        if (output.type !== "chunk") continue;
        const leaked = output.moduleIds.filter(id => id.startsWith(devOnlyDir));
        if (leaked.length) {
          this.error(`Dev-only modules in the production bundle: ${leaked.join(", ")}`);
        }
      }
    },
  };
}
