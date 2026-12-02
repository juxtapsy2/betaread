FROM node:22-slim

RUN useradd --create-home --uid 10001 appuser \
    && mkdir -p /srv \
    && chown appuser:appuser /srv

WORKDIR /srv
USER appuser

COPY --chown=appuser:appuser package.json package-lock.json ./
RUN npm ci

COPY --chown=appuser:appuser . .

EXPOSE 8081

CMD ["npx", "expo", "start", "--web", "--host", "lan"]
