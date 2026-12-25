# Linux 项目临时授权

[English](linux-project-access.en.md)

服务默认以独立账户访问只读工作区。当项目原有权限不足时，可为一个项目临时开放只读（`ro`）或读写（`rw`）权限。**同一服务的所有会话共享授权，包括项目内的隐藏文件。** 核对连接中的客户端，避开含密钥、敏感硬链接或自动执行脚本的目录。撤销不会恢复已完成的修改。

## 部署和升级

两个部署使用[同一脚本](../packaging/linux/agentdock-access)，由 root 管理的 `/etc/agentdock-access.json` 选择本机参数。不要在同一主机混装两个版本。升级前先使用旧命令检查状态并撤销已有授权。安装时使用已审核且没有活动写入授权的源码副本。

| 工作区 | 工作区所有者 | 服务账户 | 配置文件 | 挂载方式 |
| --- | --- | --- | --- | --- |
| `/home/ubuntu` | `ubuntu` | `svc-agentdock` | [ubuntu.json](../packaging/linux/ubuntu.json) | `X-mount.idmap` |
| `/home/reyin` | `reyin` | `agentdock` | [reyin/config.json](../packaging/linux/reyin/config.json) | `--map-users` 和 `--map-groups` |

使用 Python 3.9+、systemd、util-linux 及支持 ID 映射挂载的内核与文件系统。服务账户无 sudo 权限。为 `agentdock.service` 在独立挂载命名空间内只读绑定工作区，另外保护凭据目录。设置 `AGENTDOCK_DEFAULT_DIR` 为对应工作区，`AGENTDOCK_HOME` 使用独立可写私有目录。工作区必须与所有者的主目录一致。

`AGENTDOCK_PRESERVE_WORKSPACE_PERMISSIONS=true` 或旧版 `AGENTDOCK_PRESERVE_WORKSPACE_MODE=1` 均可保留工作区权限。新版程序使用 `AGENTDOCK_PROJECT_GRANTS=1` 提供请求提示。两类设置均不直接授予权限。首次修改 systemd 单元后执行 daemon-reload 并重启服务。

在仓库根目录仅执行对应主机的一组安装命令。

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

## 运行中申请与批准

1. 服务说明项目、用途和时长，在服务内运行 `agentdock-access request /home/ubuntu/example-project ro`，实际使用时替换路径。写入需要明确请求 `rw`。请求等待最多 300 秒，不会自动执行原操作。
2. 管理员核对输出，在服务器管理终端执行批准命令。超时表示停止等待，管理员之后执行的 grant 仍会独立生效。
3. 服务确认权限后重试原操作。任务完成后提前撤销。

```sh
sudo agentdock-access grant /home/ubuntu/example-project ro 600
sudo agentdock-access status
sudo agentdock-access revoke
```

默认 600 秒，上限 3600 秒。Ubuntu 最短 1 秒，保留旧式 `grant 路径 [秒数]` 的读写含义。Reyin 最短 5 秒，必须指定模式。先撤销再切换目录或模式。

目标及工作区下的各级父目录必须归工作区所有者持有，不能是隐藏目录、符号链接或挂载点。服务账户须能进入目标的父目录。Ubuntu 禁止顶层 backups、bin、snap，agentdock 下仅允许 source 子树。Reyin 禁止顶层 agentdock、githubcli、backups，路径分量限字母、数字、下划线、点和连字符，首字符限字母、数字或下划线。

## 到期和排查

脚本预先建立 systemd 定时器，撤销失败时自动重试。新文件在宿主机归工作区所有者。项目被占用或挂载路径改变时，撤销可能重启服务并中断会话。服务重启会清除临时挂载。

用 `sudo journalctl -t agentdock-access` 看日志。以下示例验证服务内的工作区挂载，按实际路径替换。工作区应显示为独立挂载点并包含 `ro`。对授权项目执行同样检查应看到 `idmapped` 和对应模式。

```sh
pid=$(systemctl show agentdock.service -p MainPID --value)
sudo nsenter -t "$pid" -m -- findmnt -T /home/ubuntu -o TARGET,OPTIONS
```
