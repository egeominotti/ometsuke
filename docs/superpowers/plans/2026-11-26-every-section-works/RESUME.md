# How to resume (read this first after an interruption)

Plan: docs/superpowers/plans/2026-11-26-every-section-works/ (23 tasks → v0.1.0).
Ledger (truth, append-only): .superpowers/sdd/README/progress.md in /Users/kernelvoid/Desktop/ometsuke-every — every "Task N: complete" line is done; never re-dispatch those.
Briefs/reports/review packages: same directory (task-N-brief.md, task-N-report.md, review-*.diff). New brief: `bash .superpowers/sdd/README/make-brief.sh N`.

Current local checkpoint, 26 November 2026. All tests run on the ometsuke-lab Proxmox guest through Tailscale.

- Main remains at the previous published state. Work continues on two local branches.
- `every-section` in `/Users/kernelvoid/Desktop/ometsuke-every` contains the policy lifecycle and console at 83b3e97, embedded by fea1c15. Tasks 1–11 have passed the policy checkpoint, including the Proxmox guest Go and browser suites recorded in the ledger.
- `every-judge` in `/Users/kernelvoid/Desktop/ometsuke-judge` is at c3c1d86, with Tasks 12–15 complete. Tasks 16 and 17 are being implemented and must be verified before integration.
- Reunite the tracks before Task 19. Tasks 18–23 remain. The append-only progress ledger and per-task reports give the exact gates and any deferred checks.
- Live paid model calls and a real switch to enforce require separate explicit approval. Stub-based model tests and real monitor-only Linux tests can proceed.

Live demo (may be gone after a reboot): VM 192.168.8.197 runs /usr/local/bin/ometsuke-demo on 127.0.0.1:7071 against real Tetragon (logs /root/ometsuke-demo/, data /root/ometsuke-demo/data); Mac tunnel `ssh -f -N -L 127.0.0.1:7071:127.0.0.1:7071 ometsuke@192.168.8.197`; container shop-api on the VM makes activity. Link with token: `sudo grep -o 'http://127.0.0.1:7071/#k=[A-Za-z0-9_-]*' /root/ometsuke-demo/err.log | tail -1` on the VM. Stop: `sudo pkill -x ometsuke-demo; sudo docker rm -f shop-api` (never pkill -f with the binary path inside an ssh command: it kills the ssh shell).
