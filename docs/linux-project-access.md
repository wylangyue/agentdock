# 本机 AgentDock 临时写入授权

本部署使用独立账户 svc-agentdock，默认只读挂载 /home/ubuntu。管理员通过服务器终端批准，MCP 客户端无法自行授权。请先核对目标目录和正在连接的客户端。

```sh
sudo agentdock-access status
sudo agentdock-access grant /home/ubuntu/agentdock/source 600
sudo agentdock-access revoke
```

示例仅授权源码目录。可替换为已有的 ubuntu 所属项目目录。时长单位为秒，默认 600，范围 1 至 3600。一次只能开启一个目录。所有会话共享该目录的权限，包括项目内隐藏文件。只对可信项目开放，避免授权包含凭据、自动运行脚本或敏感硬链接的目录。授权会允许更改和删除文件，撤销不会恢复已完成的修改。服务账户需要事先能进入目标目录。

开关在服务挂载命名空间内使用 Linux ID 映射挂载，不递归改动宿主文件权限。新文件在宿主侧归 ubuntu。每次开启前创建 systemd 单次定时器。到期或手动关闭时先改为只读，再卸载。遇到持有写句柄等导致卸载失败的情况会重启服务并中断会话。服务重启即恢复只读。可用 journalctl -t agentdock-access 查看记录。

部署使用 /usr/local/sbin/agentdock-access 的 root 所有副本，源码在 packaging/linux/agentdock-access。需要 systemd、支持 ID 映射的 mount 和文件系统、独立挂载命名空间，以及只读绑定的 /home/ubuntu。AGENTDOCK_PROJECT_GRANTS=1 启用上下文提示。AGENTDOCK_PRESERVE_WORKSPACE_MODE=1 让启动代码保留工作目录权限。两者均不直接授予写权限。
