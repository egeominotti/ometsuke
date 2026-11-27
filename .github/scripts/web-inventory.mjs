// Installed packages that contribute to the console, shared by the notices and SBOM.
import { readFileSync, realpathSync } from "node:fs";
import { join } from "node:path";
import { $ } from "bun";

export const web = realpathSync("web");
export const manifest = (dir) =>
  JSON.parse(readFileSync(join(dir, "package.json"), "utf8"));
export const embedded = new Set(
  readFileSync(".github/scripts/embedded-build-packages.txt", "utf8")
    .split("\n")
    .map((line) => line.split("#", 1)[0].trim())
    .filter(Boolean),
);

async function licenses(...args) {
  const groups = await $`${process.execPath} pm licenses --json --long ${args}`
    .cwd(web)
    .json();
  return Object.values(groups).flat();
}

export async function webInventory() {
  const selected = new Map();
  const included = new Set();
  function add(row, section) {
    if (!row.paths?.length)
      throw new Error(
        `Missing installed path in Bun's inventory for ${row.name}`,
      );
    for (const path of row.paths) {
      const dir = realpathSync(path);
      if (selected.has(dir)) continue;
      const pkg = manifest(dir);
      if (pkg.name !== row.name || !row.versions.includes(pkg.version)) {
        throw new Error(
          `Installed manifest disagrees with Bun's inventory for ${row.name}`,
        );
      }
      selected.set(dir, {
        dir,
        section,
        name: pkg.name,
        version: pkg.version,
        license: row.license,
        author: row.author ?? "",
      });
    }
  }
  for (const row of await licenses("--prod")) add(row, "runtime");
  for (const row of await licenses()) {
    if (embedded.has(row.name)) {
      add(row, "embedded");
      included.add(row.name);
    }
  }
  for (const name of embedded) {
    if (!included.has(name))
      throw new Error(`Missing embedded build package: ${name}`);
  }
  return [...selected.values()];
}

if (import.meta.main) {
  console.log(JSON.stringify(await webInventory()));
}
