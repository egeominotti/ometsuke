// CycloneDX inventory of the installed console. Only the output of a listed
// build tool ships, so its own development graph stays outside the SBOM.
import { existsSync, readFileSync, realpathSync } from "node:fs";
import { createRequire } from "node:module";
import { basename, join } from "node:path";
import { embedded, manifest, web, webInventory } from "./web-inventory.mjs";

const packages = await webInventory();
const lock = Bun.JSONC.parse(readFileSync(join(web, "bun.lock"), "utf8"));
const distributions = new Map();
for (const [id, url, , integrity] of Object.values(lock.packages)) {
  distributions.set(id, { url, integrity });
}

function component(name, version, type) {
  const segments = name.split("/");
  const purl = `pkg:npm/${segments.map(encodeURIComponent).join("/")}@${encodeURIComponent(version)}`;
  return {
    type,
    name: segments.at(-1),
    ...(segments.length === 2 && { group: segments[0] }),
    version,
    purl,
    "bom-ref": purl,
  };
}

function distribution({ name, version }) {
  const record = distributions.get(`${name}@${version}`);
  const sri = /^sha(256|384|512)-([A-Za-z0-9+/]+=*)$/.exec(
    record?.integrity ?? "",
  );
  if (!sri)
    throw new Error(`Missing locked registry digest for ${name}@${version}`);
  const content = Buffer.from(sri[2], "base64").toString("hex");
  if (content.length !== Number(sri[1]) / 4)
    throw new Error(`Invalid digest for ${name}@${version}`);
  const url =
    record.url ||
    `https://registry.npmjs.org/${name}/-/${basename(name)}-${version}.tgz`;
  return {
    type: "distribution",
    url,
    hashes: [{ alg: `SHA-${sri[1]}`, content }],
  };
}

const components = new Map();
const paths = new Map();
const edges = new Map();
const rootPackage = manifest(web);
const root = component(rootPackage.name, rootPackage.version, "application");
edges.set(root.purl, new Set());
for (const pkg of packages) {
  const c = component(pkg.name, pkg.version, "library");
  c.licenses = [{ license: { name: pkg.license } }];
  c.externalReferences = [distribution(pkg)];
  components.set(c.purl, c);
  paths.set(pkg.dir, c.purl);
  if (!edges.has(c.purl)) edges.set(c.purl, new Set());
  if (embedded.has(pkg.name)) edges.get(root.purl).add(c.purl);
}

// Resolve from each importing package. A nested installation can use a
// different version of a dependency than the top-level installation.
function addEdges(dir, ref) {
  const pkg = manifest(dir);
  const required = { ...pkg.dependencies, ...pkg.peerDependencies };
  const optional = new Set(Object.keys(pkg.optionalDependencies ?? {}));
  for (const [name, meta] of Object.entries(pkg.peerDependenciesMeta ?? {})) {
    if (meta.optional) optional.add(name);
  }
  const lookup = createRequire(join(dir, "package.json"));
  for (const name of new Set([...Object.keys(required), ...optional])) {
    const installed = lookup.resolve
      .paths(name)
      ?.map((base) => join(base, name))
      .find((path) => existsSync(join(path, "package.json")));
    const child = installed && paths.get(realpathSync(installed));
    if (child) edges.get(ref).add(child);
    else if (!optional.has(name))
      throw new Error(`Missing installed dependency ${name} of ${ref}`);
  }
}
addEdges(web, root.purl);
for (const pkg of packages) {
  if (pkg.section === "runtime") addEdges(pkg.dir, paths.get(pkg.dir));
}
const sorted = (map) => [...map.keys()].sort();
const bom = {
  bomFormat: "CycloneDX",
  specVersion: "1.7",
  version: 1,
  serialNumber: `urn:uuid:${crypto.randomUUID()}`,
  metadata: {
    timestamp: new Date().toISOString(),
    lifecycles: [{ phase: "build" }],
    tools: {
      components: [{ type: "application", name: "bun", version: Bun.version }],
    },
    component: root,
  },
  components: sorted(components).map((ref) => components.get(ref)),
  dependencies: sorted(edges).map((ref) => ({
    ref,
    dependsOn: [...edges.get(ref)].sort(),
  })),
};
console.log(JSON.stringify(bom, null, 2));
