# Linux 项目临时写入授权

[English](linux-project-access.en.md)

本指南适用于特定的 Ubuntu 部署。服务使用独立账户 svc-agentdock，默认只读挂载 /home/ubuntu。管理员通过服务器终端批准，MCP 客户端无法自行授权。请先核对目标目录和正在连接的客户端。

## 部署前检查

[管理脚本](../packaging/linux/agentdock-access)使用固定的账户、路径和服务名。其他部署需要先适配脚本。请在可信的源码副本中检查脚本，再以管理员身份安装。不要从仍有写入授权的目录安装特权脚本。

- 使用 systemd 管理 `agentdock.service`，运行账户为无 sudo 权限的 `svc-agentdock`。需要 Python 3.9+、util-linux 和支持 ID 映射挂载的 Linux 内核与文件系统。
- 在服务的独立挂载命名空间内，将 `/home/ubuntu` 只读绑定为工作区。单独保护凭据目录，确保服务账户能进入目标路径。避免递归放开整个主目录。
- 通过服务实际读取的配置设置 `AGENTDOCK_DEFAULT_DIR=/home/ubuntu`、`AGENTDOCK_PRESERVE_WORKSPACE_MODE=1` 和 `AGENTDOCK_PROJECT_GRANTS=1`。将 `AGENTDOCK_HOME` 保留在独立、可写的私有状态目录。首次修改 systemd 配置后需重新加载并重启服务。

在仓库根目录执行安装和检查。确认输出包含挂载点 `/home/ubuntu` 和选项 `ro`。

```sh
sudo install -o root -g root -m 0755 packaging/linux/agentdock-access /usr/local/sbin/agentdock-access
pid=$(systemctl show agentdock.service -p MainPID --value)
sudo nsenter -t "$pid" -m -- findmnt -T /home/ubuntu -o TARGET,OPTIONS
```

## 运行中授权

```sh
sudo agentdock-access status
sudo agentdock-access grant /home/ubuntu/example-project 600
sudo agentdock-access revoke
```

示例中的项目目录需要替换为实际路径。目标必须是已有的 `ubuntu` 所属目录，路径中不得有符号链接或隐藏目录。脚本拒绝主目录本身、顶层 `backups`、`bin`、`snap` 及 `agentdock` 下除 `source` 子树以外的目录。时长单位为秒，默认 600，范围 1 至 3600。一次只能开启一个目录。所有会话共享该目录的权限，包括项目内隐藏文件。只对可信项目开放，避免授权包含凭据、自动运行脚本或敏感硬链接的目录。授权会允许更改和删除文件，撤销不会恢复已完成的修改。服务账户需要事先能进入目标目录。

## 撤销与排查

开关在服务挂载命名空间内使用 Linux ID 映射挂载，不递归改动宿主文件权限。新文件在宿主侧归 ubuntu。每次开启前创建 systemd 单次定时器。到期或手动关闭时先改为只读，再卸载。遇到持有写句柄等导致卸载失败的情况会重启服务并中断会话。服务重启即恢复只读。可用 journalctl -t agentdock-access 查看记录。

若授权失败，先用 `sudo agentdock-access status` 检查已有授权，再检查目录所有者、服务账户的路径访问权限及只读挂载。状态命令显示脚本记录的授权，实际挂载可用上面的 `findmnt` 命令检查，将目标替换为项目路径。

`AGENTDOCK_PROJECT_GRANTS=1` 只启用上下文提示，`AGENTDOCK_PRESERVE_WORKSPACE_MODE=1` 让启动代码保留工作目录权限。两者均不直接授予写权限。
