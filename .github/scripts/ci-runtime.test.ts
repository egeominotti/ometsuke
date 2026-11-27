import { expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join, resolve } from "node:path";

const root = resolve(import.meta.dir, "../..");
const read = (name: string) => readFileSync(join(root, name), "utf8");
const yaml = (name: string) => Bun.YAML.parse(read(name));
type Step = { uses?: string; run?: string; with?: { entrypoint?: string } };
const nodeCommand =
  /(?:^|[;&|(])\s*(?:(?:if|elif|then|while|until|do|exec|command|sudo|env)\s+|[A-Za-z_]\w*=\S+\s+)*(?:["']?(?:[^\s"';&|()]+\/)?)(?:node(?:js)?|npm|npx|pnpm|yarn(?:pkg)?|corepack)["']?(?=\s|[;&|)]|$)/m;

test("the command check distinguishes a Node invocation from Bun's shebang alias", () => {
  for (const command of [
    "node index.js",
    "bun check && npm test",
    "if pnpm install",
    'exec "/usr/bin/yarn" build',
    "x=$(npx foo)",
  ])
    expect(command).toMatch(nodeCommand);
  for (const command of [
    'ln -s bun "$bin/node"',
    'test "$(command -v node)" = "$bin/node"',
    "bun run --bun playwright test",
  ])
    expect(command).not.toMatch(nodeCommand);
});

test("workflow jobs run shell commands and immutable container actions with Bun", () => {
  const visited = new Set<string>();
  const bunImage = /^FROM (\S+)/m.exec(
    read(".github/actions/service/Dockerfile"),
  )![1];
  function checkImage(image: string) {
    expect(image).toMatch(/@sha256:[0-9a-f]{64}$/);
    const name = image.split("@")[0].split("/").at(-1)!.split(":")[0];
    expect(name).not.toMatch(/^node(?:js)?$/);
    if (name === "bun") expect(image).toBe(bunImage);
  }
  function checkSteps(steps: Step[]) {
    for (const step of steps) {
      if (step.run) expect(step.run).not.toMatch(nodeCommand);
      if (step.with?.entrypoint)
        expect(step.with.entrypoint).not.toMatch(nodeCommand);
      const ref = step.uses;
      if (!ref || visited.has(ref)) continue;
      visited.add(ref);
      if (ref.startsWith("docker://")) {
        checkImage(ref.slice("docker://".length));
        continue;
      }
      expect(ref.startsWith("./")).toBe(true);
      const { runs } = yaml(join(ref, "action.yml"));
      if (runs.using === "docker" && runs.image === "Dockerfile") {
        const file = read(join(ref, runs.image));
        const images = [...file.matchAll(/^FROM (\S+)/gm)];
        expect(images.length).toBeGreaterThan(0);
        for (const [, image] of images) checkImage(image);
        for (const [, command] of file.matchAll(/^RUN (.+)/gm))
          expect(command).not.toMatch(nodeCommand);
      } else if (runs.using === "docker")
        checkImage(runs.image.replace(/^docker:\/\//, ""));
      else {
        expect(runs.using).toBe("composite");
        checkSteps(runs.steps);
      }
    }
  }
  for (const name of ["ci", "release"]) {
    const file = read(`.github/workflows/${name}.yml`);
    expect(file).not.toMatch(/\$\{\{[^}]*\bhashFiles\(/);
    const workflow = Bun.YAML.parse(file);
    for (const job of Object.values(workflow.jobs) as {
      container?: string | { image: string };
      steps: Step[];
    }[]) {
      if (job.container)
        checkImage(
          typeof job.container === "string"
            ? job.container
            : job.container.image,
        );
      checkSteps(job.steps);
    }
  }
});
