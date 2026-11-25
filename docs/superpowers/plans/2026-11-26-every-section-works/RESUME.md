# How to resume (read this first after an interruption)

Plan: docs/superpowers/plans/2026-11-26-every-section-works/ (23 tasks → v0.1.0).
Ledger (truth, append-only): .superpowers/sdd/README/progress.md in /Users/kernelvoid/Desktop/ometsuke-every — every "Task N: complete" line is done; never re-dispatch those.
Briefs/reports/review packages: same directory (task-N-brief.md, task-N-report.md, review-*.diff). New brief: `bash .superpowers/sdd/README/make-brief.sh N`.

Two tracks (maintainer asked for speed):
- Track A — worktree /Users/kernelvoid/Desktop/ometsuke-every, branch every-section: 1–7 then 8 → 9 → 10 → 11, later 19–23.
- Track B — worktree /Users/kernelvoid/Desktop/ometsuke-judge, branch every-judge (from b6f02ed): 12–15, then merge every-section into every-judge once Task 7 is complete, then 16 → 17 → 18.
- Tracks reunite (merge every-judge into every-section) before 19.

MERGED 2026-11-25 23:35 at the maintainer's request: every-judge (Tasks 12–15) was merged into every-section (32d0be0), main was merged in (5c15459), the console rebuilt (705da67), and main fast-forwarded to 705da67 — CI on main green (run 45713773932). main, every-section and every-judge's work are now one line; resume from main: branch every-section (= main) in /Users/kernelvoid/Desktop/ometsuke-every; for a parallel Judge track, recreate every-judge from main in /Users/kernelvoid/Desktop/ometsuke-judge (`git -C /Users/kernelvoid/Desktop/ometsuke-judge checkout -B every-judge origin/main`). The "merge every-section into every-judge" step below is done.

State at 2026-11-25 23:40 — STOPPED by the maintainer ("fermati, commit e push"); trees clean, no work lost:
- Complete: 1, 2, 3, 4, 5, 13, 14, 15.
- Task 6 (health): fix round 1 committed 6186f03 + dist 1a9351f. Only its own final e2e run was interrupted. Resume: run the gates (go test -race ./..., pnpm --dir web e2e, pnpm visual) and a scoped re-review of 6186f03 against the Task 6 fix-round findings in the ledger, then "Task 6: complete".
- Task 7 (audit): implemented fe20613 (+ fd24356, dist 1f49450). Its review was stopped before reporting. Resume: dispatch the review again (opus) with review-task7.diff and the probes listed in the ledger entry.
- Task 8 (policy domain): implementer stopped before writing anything. Resume: dispatch it again from task-8-brief.md, BASE 1f49450.
- Task 12 (redaction/budget): fix round 2 stopped before writing anything. Resume: dispatch round 2 again (fresh opus implementer) with the ledger's structural-redaction ruling and the re-review's probe files in scratchpad t12r (copy them into the brief if the scratchpad is gone: the ledger lists every input).
- Then: when Task 12 and Task 7 are complete, merge every-section into every-judge (expect small conflicts in port.Repos, porttest/store.go, sqlite/txn.go, RunStoreContract: keep both sides) and start 16 (carry Task 7's Subject/Detail ruling); track A continues 9 → 10 → 11.
- Not done until the maintainer gives keys and the word: real jev/Liquid/Claude calls (OMETSUKE_REAL_JUDGE, ANTHROPIC_API_KEY); switching ometsuke-lab-enforce to enforce.

Live demo (may be gone after a reboot): VM 192.168.8.197 runs /usr/local/bin/ometsuke-demo on 127.0.0.1:7071 against real Tetragon (logs /root/ometsuke-demo/, data /root/ometsuke-demo/data); Mac tunnel `ssh -f -N -L 127.0.0.1:7071:127.0.0.1:7071 ometsuke@192.168.8.197`; container shop-api on the VM makes activity. Link with token: `sudo grep -o 'http://127.0.0.1:7071/#k=[A-Za-z0-9_-]*' /root/ometsuke-demo/err.log | tail -1` on the VM. Stop: `sudo pkill -x ometsuke-demo; sudo docker rm -f shop-api` (never pkill -f with the binary path inside an ssh command: it kills the ssh shell).
