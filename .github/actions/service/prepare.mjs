// Fetch the prebuilt clients; all of their dependencies are already bundled.
import { $ } from "bun";
import { unlink } from "node:fs/promises";
import pins from "./package.json";

for (const [output, [name, path, sha256]] of Object.entries(pins.bundles)) {
  const source = pins.dependencies[name];
  const ref = source.split("#").at(-1);
  if (
    source !== `github:actions/${name}#${ref}` ||
    !/^[0-9a-f]{40}$/.test(ref)
  ) {
    throw new Error(`Invalid GitHub Actions source for ${name}`);
  }
  const url = `https://raw.githubusercontent.com/actions/${name}/${ref}/${path}`;
  const input = `${output}.mjs`;
  await $`curl --proto =https --proto-redir =https --retry 3 --retry-all-errors --fail --silent --show-error --location ${url} -o ${input}`;
  const bytes = await Bun.file(input).arrayBuffer();
  if (new Bun.CryptoHasher("sha256").update(bytes).digest("hex") !== sha256) {
    throw new Error(`Unexpected SHA-256 for ${name}@${ref}/${path}`);
  }
  // ncc bundles mix ESM imports and CommonJS exports. Compile them once.
  await $`${process.execPath} build --target=bun --format=cjs ${input} --outfile ${output + ".cjs"}`;
  await unlink(input);
}
