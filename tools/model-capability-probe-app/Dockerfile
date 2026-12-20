FROM node:22-alpine
ENV NODE_ENV=production HOST=0.0.0.0 PORT=4173
WORKDIR /app
COPY --chown=node:node package.json package-lock.json THIRD_PARTY_NOTICES.md ./
RUN npm ci --omit=dev --ignore-scripts
COPY --chown=node:node backend ./backend
COPY --chown=node:node frontend ./frontend
USER node
EXPOSE 4173
CMD ["node", "backend/server.mjs"]
