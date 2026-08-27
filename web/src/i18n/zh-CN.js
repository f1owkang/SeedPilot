export default {
  common: { confirm: '确定', cancel: '取消', refreshFailed: '刷新失败，稍后自动重试', logout: '退出' },
  nav: {
    dashboard: '仪表盘',
    wizard: '向导',
    torrents: '下载器',
    settings: '设置',
    nodes: '节点'
  },
  login: {
    title: 'SeedPilot',
    placeholder: '访问令牌',
    submit: '登录',
    hintTitle: '如何找到访问令牌？',
    hintLog: '终端启动日志里搜索 web ui ready，后面那串就是令牌',
    hintDocker: 'Docker 部署可在宿主机执行下方命令读取',
    dockerCmd: 'docker compose exec seedpilot cat /data/web-token.txt',
    copy: '复制',
    copied: '已复制',
    errNetwork: '无法连接服务，请确认 SeedPilot 正在运行',
    errUnauthorized: '令牌不正确',
    checkHint: '请输入启动日志中打印的访问令牌'
  }
}
