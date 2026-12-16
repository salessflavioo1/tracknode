FROM node:24-alpine AS build
WORKDIR /app
RUN corepack enable
COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
RUN pnpm build

FROM nginx:1.29-alpine
# O nginx substitui ${API_UPSTREAM} neste template ao iniciar (imagem oficial).
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY nginx-seguranca.conf /etc/nginx/snippets/seguranca.conf
COPY --from=build /app/dist /usr/share/nginx/html
ENV API_UPSTREAM=api:8080
EXPOSE 80
