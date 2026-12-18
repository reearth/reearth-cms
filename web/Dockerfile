FROM node:26.15.0-slim@sha256:d1bc497dd8ceb2b022365a924f667bca16d1cfe64079911ede70f426a8346818 AS builder
WORKDIR /app

ARG NODE_OPTIONS="--max-old-space-size=4096"
ARG GITHUB_SHA
ENV NODE_OPTIONS=$NODE_OPTIONS
ENV GITHUB_SHA=$GITHUB_SHA

# Node 26+ images no longer ship Yarn.
RUN --mount=type=cache,target=/root/.npm,sharing=locked \
    npm install -g yarn@1.22.22

RUN --mount=type=bind,source=package.json,target=package.json \
    --mount=type=bind,source=yarn.lock,target=yarn.lock \
    --mount=type=cache,target=/root/.yarn,sharing=locked \
    --mount=type=cache,target=/app/node_modules,sharing=locked \
    yarn install --frozen-lockfile --production=false

RUN --mount=type=bind,source=package.json,target=package.json \
    --mount=type=bind,source=yarn.lock,target=yarn.lock \
    --mount=type=bind,source=index.html,target=index.html \
    --mount=type=bind,source=tsconfig.json,target=tsconfig.json \
    --mount=type=bind,source=vite.config.ts,target=vite.config.ts \
    --mount=type=bind,source=src,target=src \
    --mount=type=bind,source=public,target=public \
    --mount=type=cache,target=/root/.yarn,sharing=locked \
    --mount=type=cache,target=/app/node_modules,sharing=locked \
    --mount=type=cache,target=/app/node_modules/.cache,sharing=locked \
    yarn build

FROM nginx:1.31-alpine@sha256:7fc0fb4af7bf006aeb31aea88069976060f8f0a0a86b667126742cc17f4e31ae
WORKDIR /usr/share/nginx/html

# Quiet the Nginx startup logs.
ENV NGINX_ENTRYPOINT_QUIET_LOGS=true

# Default to Cloud Run port.
# Ref: https://cloud.google.com/run/docs/reference/container-contract#port
ENV PORT=8080

# Defaults Google Cloud Load Balancer header.
# Ref: https://cloud.google.com/load-balancing/docs/https#target-proxies
ENV REAL_IP_HEADER=X-Forwarded-For

# Default values.
ENV REEARTH_CMS_TITLE=
ENV REEARTH_CMS_FAVICON_URL=
ENV REEARTH_CMS_API=null
ENV REEARTH_CMS_AUTH0_AUDIENCE=
ENV REEARTH_CMS_AUTH0_CLIENT_ID=
ENV REEARTH_CMS_AUTH0_DOMAIN=
ENV REEARTH_CMS_COVER_IMAGE_URL=null
ENV REEARTH_CMS_LOGO_URL=null
ENV REEARTH_CMS_MULTI_TENANT=null
ENV REEARTH_CMS_DISABLE_WORKSPACE_UI=null
ENV REEARTH_CMS_DASHBOARD_BASE_URL=null
ENV REEARTH_CMS_VISUALIZER_BASE_URL=null
ENV REEARTH_CMS_FLOW_BASE_URL=null
ENV REEARTH_CMS_COOKIE_POLICY_URL=null
ENV REEARTH_CMS_TILES_URL=null
ENV REEARTH_CMS_TERRAIN_URL=null
ENV REEARTH_CMS_TILES_TOKEN=null

RUN --mount=type=cache,target=/var/cache/apk \
    apk add jq

COPY --from=builder --chown=nginx:nginx /app/dist /usr/share/nginx/html
COPY --chown=nginx:nginx docker/nginx.conf.template /etc/nginx/templates/nginx.conf.template
COPY --chown=nginx:nginx docker/40-envsubst-on-reearth-config.sh /docker-entrypoint.d
COPY --chown=nginx:nginx docker/reearth_config.json.template /opt/reearth-cms/reearth_config.json.template

ENTRYPOINT ["/docker-entrypoint.sh"]
CMD ["nginx", "-g", "daemon off;"]
