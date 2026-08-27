export default {
  common: { confirm: '确定', cancel: '取消', refreshFailed: '刷新失败，稍后自动重试', refreshNow: '刷新', logout: '退出', viewAll: '查看全部', copied: '已复制' },
  nav: {
    groupOverview: '概览',
    groupManage: '管理',
    dashboard: '仪表盘',
    wizard: '向导',
    torrents: '下载器',
    settings: '设置',
    nodes: '节点'
  },
  dashboard: {
    st_pushed: '辅种成功', st_failed: '失败', st_skipped: '跳过',
    st_netNew: '新匹配', st_netTotal: '节点总数',
    lastRun: '上次运行', runBtn: '立即辅种',
    recentTitle: '最近结果', recentMini: '最近辅种',
    fAll: '全部', f_pushed: '成功', f_failed: '失败', f_skipped: '跳过', f_matched: '已匹配',
    kwPlaceholder: '按标题过滤（当前页）', emptyFiltered: '没有匹配的结果',
    trendTitle: '近 14 天走势',
    colTitle: '标题', colSize: '大小', colStatus: '状态', colTime: '时间', colInfo: '信息',
    runQueued: '已触发新一轮辅种'
  },
  settings: {
    schedTitle: '调度与存储', interval: '辅种间隔(分钟)', intervalPh: '默认 360',
    dataRoot: '数据目录', dataRootPh: '留空使用下载器默认',
    netTitle: '网络', netEnable: '启用去中心化匹配', bootstrap: '引导节点（只读）',
    bootstrapEmpty: '（未配置）', save: '保存设置', saved: '设置已保存'
  },
  wizard: {
    stepDownloader: '下载器', stepSite: '站点', stepSched: '调度',
    dlTitle: '连接下载器', dlType: '类型', dlUrl: '地址', dlUser: '用户名', dlPass: '密码',
    dlPassPh: '留空表示无密码',
    dlTest: '测试连接', testBtn: '测试', next: '下一步', prev: '上一步',
    siteTitle: '绑定站点', siteName: '站点名', siteNamePh: '如 mysite', siteUrl: '地址',
    cookie: 'Cookie', cookiePh: '粘贴站点 Cookie（可留空）',
    searchPath: '搜索路径', downloadPath: '下载路径', siteTest: '测试站点',
    schedTitle: '调度设置', finish: '完成',
    okDownloader: n => `连接成功，检测到 ${n} 个种子`,
    okSite: n => `站点可用，检索到 ${n} 条结果`,
    dlFail: '连接失败', siteFail: '站点不可用',
    done: '配置已保存'
  },
  torrents: {
    updated: '更新于',
    empty: '未获取到种子',
    colName: '名称',
    colHash: 'Hash',
    colDownloader: '下载器',
    colSize: '大小',
    colState: '状态',
    st_seeding: '做种中',
    st_downloading: '下载中',
    st_paused: '已暂停',
    st_unknown: '未知',
    copyHash: '复制 Hash',
    searchPh: '搜索名称或 Hash',
    tip: '数据来自各下载器的实时状态，无法连接时对应下载器条目会被跳过'
  },
  nodes: {
    empty: '暂无映射记录',
    noTitle: '(无标题)',
    total: '映射记录总数',
    colTitle: '标题',
    colHashA: '哈希 A',
    colHashB: '哈希 B',
    colFirstSeen: '首次出现'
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
