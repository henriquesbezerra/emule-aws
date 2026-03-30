# syntax=docker/dockerfile:1
# SSR (Astro + @astrojs/node standalone). Imagem final: apenas dist + dependências de produção.

FROM node:22-alpine AS builder
WORKDIR /app
ENV ASTRO_TELEMETRY_DISABLED=1

COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci

COPY . .
RUN npm run build

FROM node:22-alpine AS runner
WORKDIR /app

ARG VERSION=dev
ARG REPO_URL=
LABEL org.opencontainers.image.title="emule-aws-web"
LABEL org.opencontainers.image.description="Painel web (Astro SSR) para o emule-aws"
LABEL org.opencontainers.image.source="${REPO_URL}"
LABEL org.opencontainers.image.licenses="MIT"
LABEL org.opencontainers.image.version="${VERSION}"

ENV NODE_ENV=production
ENV HOST=0.0.0.0
ENV PORT=4321

COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm \
    npm ci --omit=dev \
    && npm cache clean --force

COPY --from=builder /app/dist ./dist

RUN addgroup -g 1001 -S astro && adduser -S astro -u 1001 -G astro \
  && chown -R astro:astro /app

USER astro

EXPOSE 4321

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
  CMD wget -qO- http://127.0.0.1:4321/ >/dev/null || exit 1

CMD ["node", "./dist/server/entry.mjs"]
