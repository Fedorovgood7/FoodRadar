FROM node:24-bookworm-slim AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build
FROM node:24-bookworm-slim
WORKDIR /app
COPY --from=build --chown=node:node /app/.next/standalone ./
COPY --from=build /app/public ./public
COPY --from=build --chown=node:node /app/.next/static ./.next/static
ENV HOSTNAME=0.0.0.0
USER node
CMD ["node","server.js"]
