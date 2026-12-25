# Temporary Linux project write access

[中文](linux-project-access.md)

A server administrator can temporarily allow writes to one project in a read-only workspace. **All sessions on the service share the grant**, including access to hidden files inside that project. Review connected clients and avoid projects containing credentials, sensitive hard links or automatically executed scripts. A grant permits edits and deletions. Revoking access preserves changes already made.

## Deployment checks

The [helper](../packaging/linux/agentdock-access) uses fixed Ubuntu account names, paths and a systemd unit name. Adapt it before using a different layout. Review and install it from a trusted checkout outside any active write grant.

- Run `agentdock.service` as `svc-agentdock` without sudo. The helper requires Python 3.9+, util-linux, systemd and a Linux kernel and filesystem supporting ID-mapped mounts.
- Bind `/home/ubuntu` read-only inside the service's own mount namespace. Protect credential directories separately. The service account must already be able to traverse the project path.
- Set `AGENTDOCK_DEFAULT_DIR=/home/ubuntu` in the service environment. Set `AGENTDOCK_PRESERVE_WORKSPACE_MODE=1` to preserve workspace permissions at startup and `AGENTDOCK_PROJECT_GRANTS=1` to show instructions in the agent context. Neither flag grants writes. Keep `AGENTDOCK_HOME` in a private writable state directory. Reload systemd and restart the service after changing unit settings.

Run these commands from the repository root. Check that the mount target is `/home/ubuntu` and its options include `ro`.

```sh
sudo install -o root -g root -m 0755 packaging/linux/agentdock-access /usr/local/sbin/agentdock-access
pid=$(systemctl show agentdock.service -p MainPID --value)
sudo nsenter -t "$pid" -m -- findmnt -T /home/ubuntu -o TARGET,OPTIONS
```

## Approve a project while a task runs

Replace the example path with an existing directory owned by `ubuntu`. Paths containing symlinks or hidden directories are rejected. The home directory itself and the top-level `backups`, `bin` and `snap` directories are protected. Under `agentdock`, only the `source` subtree is eligible.

```sh
sudo agentdock-access status
sudo agentdock-access grant /home/ubuntu/example-project 600
```

The duration defaults to 600 seconds and accepts 1–3600 seconds. Only one directory can be active at a time. The helper schedules expiry through systemd before making the directory writable. ID mapping keeps new files owned by `ubuntu` on the host without recursively changing permissions.

## Revoke and troubleshoot

Use `sudo agentdock-access revoke` to close the grant early. The helper remounts the project read-only before detaching it. A busy writer or failed detach can trigger a service restart and interrupt sessions. Restarting the service also clears the grant.

Check the recorded grant with `sudo agentdock-access status` and audit events with `sudo journalctl -t agentdock-access`. To inspect actual mount options, repeat the namespace check above with the project path as the argument to `findmnt -T`.
