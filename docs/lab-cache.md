# Go build cache on ometsuke-lab

The lab guest's Go 1.27.4 toolchain keeps unused build objects for five days.
On 27 November 2026 the `ometsuke` account's build cache occupied 31.43 GiB.
Reclaiming objects with modification times older than six hours returned
23.52 GiB to the root filesystem in three seconds.

The account's systemd timer checks free space every 15 minutes while its
user manager runs. A missed check runs on the next login. Below 16 GiB
free, the service checks for running Go tools before starting cleanup.
It selects regular files owned by `ometsuke` whose names match Go build
objects in the default cache's hexadecimal directories and whose modification
times are more than six hours old. Active compilations can postpone a
cleanup, and a build can consume space between checks.

From the source checkout on the guest, run these commands as `ometsuke` to
install the units and inspect the schedule.

```sh
unit=ometsuke-go-build-cache
units="$HOME/.config/systemd/user"
mkdir -p "$units"
systemd-analyze --user verify "dev/lab-cache/$unit.service" "dev/lab-cache/$unit.timer"
install -m 0600 "dev/lab-cache/$unit.service" "dev/lab-cache/$unit.timer" "$units/"
systemctl --user daemon-reload
systemctl --user enable --now "$unit.timer"
systemctl --user list-timers "$unit.timer"
```

To inspect a cleanup, run `journalctl --user -u ometsuke-go-build-cache.service`.
To remove the timer and its service, run the following as the same user.

```sh
unit=ometsuke-go-build-cache
units="$HOME/.config/systemd/user"
systemctl --user disable --now "$unit.timer"
systemctl --user stop "$unit.service"
rm -- "$units/$unit.timer" "$units/$unit.service"
systemctl --user daemon-reload
```
