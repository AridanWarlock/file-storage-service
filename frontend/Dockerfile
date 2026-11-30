FROM node:24-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM nginxinc/nginx-unprivileged:stable-alpine
ENV NGINX_ENVSUBST_FILTER=^API_UPSTREAM$ \
    UPLOAD_MAX_FILES=20 UPLOAD_MAX_FILE_BYTES=268435456 UPLOAD_MAX_BODY_BYTES=1073741824
COPY nginx.conf /etc/nginx/templates/default.conf.template
COPY --chmod=755 runtime-config.sh /docker-entrypoint.d/15-runtime-config.sh
COPY --from=build /src/dist/index.html /etc/nginx/index.html.template
COPY --from=build --chown=101:101 /src/dist /usr/share/nginx/html
