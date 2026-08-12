# Build context: ./web
FROM node:22-alpine AS build

WORKDIR /src
COPY package.json package-lock.json* ./
RUN npm ci || npm install

COPY . .
RUN npm run build

FROM node:22-alpine

ENV NODE_ENV=production
ENV PORT=3000
WORKDIR /app

RUN adduser -D -u 10001 app
COPY --from=build /src/.output /app/.output
RUN chown -R app:app /app
USER app

EXPOSE 3000
CMD ["node", ".output/server/index.mjs"]
