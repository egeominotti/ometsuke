import { afterEach, beforeEach, expect, test } from "bun:test";
import {
  chmodSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { join } from "node:path";
import { tmpdir } from "node:os";

const workflow = Bun.YAML.parse(
  readFileSync(join(import.meta.dir, "../workflows/release.yml"), "utf8"),
);
const steps = workflow.jobs.release.steps as { name: string; run: string }[];
const download = steps.find(
  (step) => step.name === "Download and verify this run's artifacts",
)!.run;
const publish = steps.find((step) => step.name === "Create the release")!.run;
const commit = "c".repeat(40);
const first = "a".repeat(40);
const second = "b".repeat(40);
let dir: string;

beforeEach(() => {
  dir = mkdtempSync(join(tmpdir(), "ometsuke-release-"));
});
afterEach(() => rmSync(dir, { recursive: true, force: true }));

function command(script: string, env: Record<string, string> = {}) {
  return Bun.spawnSync(["bash", "-euo", "pipefail", "-c", script], {
    cwd: dir,
    env: {
      ...process.env,
      PATH: `${dir}:${process.env.PATH}`,
      RUNNER_TEMP: dir,
      GITHUB_REPOSITORY: "example/console",
      GITHUB_RUN_ID: "42",
      ARTIFACTS: "notes",
      TAG: "v1.2.3",
      COMMIT: commit,
      ...env,
    },
  });
}
function gh(script: string) {
  writeFileSync(join(dir, "gh"), "#!/bin/bash\nset -eu\n" + script);
  chmodSync(join(dir, "gh"), 0o755);
}

for (const corrupt of [false, true]) {
  test(
    corrupt
      ? "a mismatched artifact digest stops extraction"
      : "a retry downloads the newest unexpired artifact by ID",
    () => {
      writeFileSync(join(dir, "notes.md"), "package notes\n");
      expect(
        command("python3 -m zipfile -c stored.zip notes.md").exitCode,
      ).toBe(0);
      const digest = corrupt
        ? "0".repeat(64)
        : new Bun.CryptoHasher("sha256")
            .update(readFileSync(join(dir, "stored.zip")))
            .digest("hex");
      const artifact = (
        id: number,
        name: string,
        expired: boolean,
        day: string,
      ) => ({
        id,
        name,
        expired,
        created_at: `2026-01-${day}T00:00:00Z`,
        digest: `sha256:${digest}`,
      });
      writeFileSync(
        join(dir, "metadata"),
        JSON.stringify({
          artifacts: [
            artifact(5, "notes", false, "10"),
            artifact(4, "notes", false, "10"),
            artifact(8, "notes", true, "11"),
            artifact(9, "other", false, "12"),
          ],
        }),
      );
      gh(`case "$*" in
      *"repos/example/console/actions/runs/42/artifacts"*) cat "$RUNNER_TEMP/metadata" ;;
      "api repos/example/console/actions/artifacts/5/zip") cat "$RUNNER_TEMP/stored.zip" ;;
      *) exit 9 ;;
    esac`);
      expect(command(download).exitCode === 0).toBe(!corrupt);
      const result = join(dir, "notes/notes.md");
      expect(existsSync(result)).toBe(!corrupt);
      if (!corrupt)
        expect(readFileSync(result, "utf8")).toBe("package notes\n");
    },
  );
}

for (const [kind, target, mergeBase, allowed] of [
  ["lightweight", commit, commit, true],
  ["annotated", commit, commit, true],
  ["moved", first, commit, false],
  ["diverged", commit, first, false],
] as const) {
  test(`publishing checks the remote tag and main ancestry (${kind})`, () => {
    mkdirSync(join(dir, "dist"));
    mkdirSync(join(dir, "notes"));
    const reference =
      kind === "annotated"
        ? { type: "tag", sha: first }
        : { type: "commit", sha: target };
    gh(`case "$*" in
      "api repos/example/console/git/ref/tags/v1.2.3 --jq .object") echo '${JSON.stringify(reference)}' ;;
      "api repos/example/console/git/tags/${first} --jq .object") echo '{"type":"tag","sha":"${second}"}' ;;
      "api repos/example/console/git/tags/${second} --jq .object") echo '{"type":"commit","sha":"${commit}"}' ;;
      "api repos/example/console/compare/${commit}...main --jq .merge_base_commit.sha") echo '${mergeBase}' ;;
      "release create v1.2.3 --verify-tag "*) touch "$RUNNER_TEMP/published" ;;
      *) exit 9 ;;
    esac`);
    expect(command(publish).exitCode === 0).toBe(allowed);
    expect(existsSync(join(dir, "published"))).toBe(allowed);
  });
}
