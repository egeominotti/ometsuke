import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dir, "../..");
const yaml = (name: string) =>
  Bun.YAML.parse(readFileSync(join(root, name), "utf8"));

test("workflow actions use shell steps or immutable container images", () => {
  const visited = new Set<string>();
  const external: string[] = [];
  function check(ref: string) {
    if (visited.has(ref)) return;
    visited.add(ref);
    if (ref.startsWith("docker://")) {
      expect(ref).toMatch(/@sha256:[0-9a-f]{64}$/);
    } else if (ref.startsWith("./")) {
      const { runs } = yaml(join(ref, "action.yml"));
      if (runs.using === "docker" && runs.image === "Dockerfile") {
        const file = readFileSync(join(root, ref, runs.image), "utf8");
        const images = [...file.matchAll(/^FROM (\S+)/gm)];
        expect(images.length).toBeGreaterThan(0);
        for (const [, image] of images) check(`docker://${image}`);
      } else if (runs.using === "docker") check(runs.image);
      else {
        expect(runs.using).toBe("composite");
        for (const step of runs.steps) if (step.uses) check(step.uses);
      }
    } else {
      external.push(ref);
    }
  }
  for (const name of ["ci", "release"]) {
    const workflow = yaml(`.github/workflows/${name}.yml`);
    for (const job of Object.values(workflow.jobs) as { steps: { uses?: string }[] }[])
      for (const step of job.steps) if (step.uses) check(step.uses);
  }
  expect(external).toEqual([]);
});
