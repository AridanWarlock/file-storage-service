FROM node:24-alpine AS build
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
ARG UPLOAD_MAX_FILES
ARG UPLOAD_MAX_FILE_BYTES
ARG UPLOAD_MAX_BODY_BYTES
RUN VITE_UPLOAD_MAX_FILES="${UPLOAD_MAX_FILES}" \
    VITE_UPLOAD_MAX_FILE_BYTES="${UPLOAD_MAX_FILE_BYTES}" \
    VITE_UPLOAD_MAX_BODY_BYTES="${UPLOAD_MAX_BODY_BYTES}" \
    npm run build

FROM nginxinc/nginx-unprivileged:stable-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html
