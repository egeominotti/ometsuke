# GitHub supplies its short-lived cache and artifact credentials to container actions.
FROM oven/bun:1.4.4-slim@sha256:1846adf22496bd711036aae8be147e57bdebbaea2e5264e3e0b5af1db187d9a4
RUN apt-get update -qq && apt-get install -qq --no-install-recommends curl zstd && rm -rf /var/lib/apt/lists/*
WORKDIR /opt/actions
ENV PATH="/opt/actions:${PATH}"
COPY package.json prepare.mjs ./
RUN bun prepare.mjs && chmod 0444 *.cjs
COPY run save ./
RUN chmod 0555 run save
