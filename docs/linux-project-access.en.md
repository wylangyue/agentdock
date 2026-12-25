# Temporary Linux project access

[中文](linux-project-access.md)

AgentDock can request read-only (`ro`) or read-write (`rw`) access to a project while a task runs. **Every session on the service shares this access**, including hidden files in the approved directory. Check connected clients and avoid sensitive hard links, credentials and automatically executed scripts. Revocation preserves completed changes.

## Install or upgrade

Both profiles use the [same helper](../packaging/linux/agentdock-access). Before upgrading, check status and revoke any existing grant with the old helper. Install from a reviewed checkout outside active write grants. Install only the matching profile.

| Workspace | Owner | Service user | Profile | Mount syntax |
| --- | --- | --- | --- | --- |
| `/home/ubuntu` | `ubuntu` | `svc-agentdock` | [ubuntu.json](../packaging/linux/ubuntu.json) | `X-mount.idmap` |
| `/home/reyin` | `reyin` | `agentdock` | [reyin/config.json](../packaging/linux/reyin/config.json) | `--map-users` and `--map-groups` |

Use Python 3.9+, systemd, util-linux and a kernel and filesystem supporting ID-mapped mounts. Run `agentdock.service` without sudo. Bind the owner's home directory read-only in the service's private mount namespace. Protect credentials separately. Set `AGENTDOCK_DEFAULT_DIR` to that workspace and keep `AGENTDOCK_HOME` private and writable.

Set `AGENTDOCK_PRESERVE_WORKSPACE_PERMISSIONS=true` or the legacy `AGENTDOCK_PRESERVE_WORKSPACE_MODE=1` to preserve workspace permissions. With the updated binary, `AGENTDOCK_PROJECT_GRANTS=1` enables request instructions. Neither setting grants access. Reload systemd and restart the service after unit changes.

### Ubuntu

```sh
sudo install -o root -g root -m 0644 packaging/linux/ubuntu.json /etc/agentdock-access.json
sudo install -o root -g root -m 0755 packaging/linux/agentdock-access /usr/local/sbin/agentdock-access
```

### Reyin

```sh
sudo install -o root -g root -m 0644 packaging/linux/reyin/config.json /etc/agentdock-access.json
sudo install -o root -g root -m 0755 packaging/linux/agentdock-access /usr/local/bin/agentdock-access
```

## Approve a request

1. Explain the scope and run `agentdock-access request /home/ubuntu/example-project ro` inside the service, substituting the real path. Use `rw` only for writes. The command waits up to 300 seconds.
2. Check the printed approval command and run it in the administrator terminal. A grant issued after the request times out still takes effect independently.
3. Retry the original operation after approval. Revoke early when finished.

```sh
sudo agentdock-access grant /home/ubuntu/example-project ro 600
sudo agentdock-access status
sudo agentdock-access revoke
```

The default is 600 seconds and the maximum is 3600. Ubuntu accepts 1 second or more and retains the old write syntax `grant PATH [seconds]`. Reyin requires an explicit mode and at least 5 seconds. Revoke before changing the active directory or mode.

The workspace owner must own each directory below the workspace along the path. Avoid symlinks, hidden directories and mount points. The service user must be able to traverse the parent. Ubuntu protects top-level backups, bin and snap and allows only the source subtree under agentdock. Reyin protects agentdock, githubcli and backups and restricts components to ASCII letters, digits, underscores, dots and hyphens with an alphanumeric or underscore first character.

## Expiry and troubleshooting

The helper schedules expiry before granting access. Systemd retries failed expiry jobs. New files belong to the workspace owner on the host. A busy or moved mount can trigger a service restart, interrupting sessions. Restarting the service clears the temporary mount.

Check `sudo journalctl -t agentdock-access` for audit events. Substitute the actual workspace below and verify a separate read-only mount. For an approved project, look for `idmapped` and the requested mode.

```sh
pid=$(systemctl show agentdock.service -p MainPID --value)
sudo nsenter -t "$pid" -m -- findmnt -T /home/ubuntu -o TARGET,OPTIONS
```
