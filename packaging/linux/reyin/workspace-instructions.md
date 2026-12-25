## AgentDock 临时项目权限

工作区为 /home/reyin。遇到权限不足时，向用户说明需要访问的具体目录、原因和操作。可以用 exec_command 运行 `/usr/local/bin/agentdock-access request /home/reyin/项目目录 ro` 并把输出的本机授权命令交给用户。仅在确实需要修改文件时改用 rw。请求等待最多 300 秒，执行时可用较短的 yield_time_ms 先返回授权提示。授权成功后重试原操作。不要在服务内调用 sudo 或自行提权。权限由整个 AgentDock 服务共享，完成后提醒用户执行 `sudo /usr/local/bin/agentdock-access revoke`。
