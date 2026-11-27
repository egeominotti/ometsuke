# GitHub supplies its short-lived cache and artifact credentials to container actions.
FROM oven/bun:1.4.4-slim@sha256:1846adf22496bd711036aae8be147e57bdebbaea2e5264e3e0b5af1db187d9a4
RUN apt-get update -qq && apt-get install -qq --no-install-recommends zstd && rm -rf /var/lib/apt/lists/*
WORKDIR /opt/actions
ENV PATH="/opt/actions:${PATH}"
# actions/cache v6.1.0 and actions/upload-artifact v7.0.2. Preserve GitHub's
# transport, retries, cache state, artifact digest and retention handling.
ADD --checksum=sha256:79a05f72974c12e3796bf09c897fce453a855f5f4a4abc980be6f671c545954d https://raw.githubusercontent.com/actions/cache/55cc8345863c7cc4c66a329aec7e433d2d1c52a9/dist/restore/index.js cache-restore.mjs
ADD --checksum=sha256:9193aa9dbe5025f2bf39802ae241470af35c5e5737fd4bec6e1d6dbaad153bb4 https://raw.githubusercontent.com/actions/cache/55cc8345863c7cc4c66a329aec7e433d2d1c52a9/dist/save/index.js cache-save.mjs
ADD --checksum=sha256:c0e58b240360573e6d6c82ea1bb22deff4f85883e00211a52bd27822c3a22617 https://raw.githubusercontent.com/actions/upload-artifact/cf430e030ddbb5b0abf93d22962f4752f3646cd9/dist/upload/index.js upload.mjs
COPY run save ./
# GitHub's ncc bundles mix ESM imports and CommonJS exports. Normalize the
# module format with the pinned Bun compiler before starting any job client.
RUN for source in *.mjs; do bun build --target=bun --format=cjs "$source" --outfile "${source%.mjs}.cjs" || exit 1; done \
    && rm ./*.mjs && chmod 0555 run save && chmod 0444 *.cjs
