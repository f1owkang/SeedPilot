# SeedPilot UI Design Tokens（卡片式 · Vant 保留）

> 目标：seedpilot 是简单易上手的工具——保持 Vant 移动组件库，走**卡片式风格**，把观感从"默认 Vant 灰"打磨成"清爽精致"。
> 实现方式：Vant 全部保留，主题用 CSS 变量统一覆盖（--van-*），页面以卡片为基本单元组织。
> 所有改动在 web/src/ 内完成，npm run build 通过后提交。

## 设计原则
1. 卡片是基本单元：信息一律装进卡片，页面 = 卡片流
2. 明亮清爽：浅色底 + 白卡片 + 柔和阴影，新手友好
3. 单一品牌绿：主按钮/激活态/关键数字用 #22c55e，其余克制
4. 状态可见：做种/下载/校验/错误用浅底 pill 徽章，一眼看懂
5. 大留白大圆角：卡片 12-16px 圆角、16px 内边距、页面 24px 留白

## 色彩 Tokens
| Token | 值 | 用途 |
|---|---|---|
| --bg-page | #f5f6f8 | 页面底色（浅灰，衬托白卡片） |
| --bg-card | #ffffff | 卡片/面板 |
| --bg-hover | #f0f1f4 | hover 态 |
| --bg-inset | #fafbfc | 输入框/内嵌区 |
| --border | #eceef1 | 分割线/描边 |
| --text-primary | #1a1d21 | 主文字 |
| --text-secondary | #5c6470 | 正文/描述 |
| --text-tertiary | #9aa1ac | 元数据/占位 |
| --brand | #22c55e | 品牌绿：主按钮/激活/关键数字 |
| --brand-hover | #16a34a | 悬停 |
| --brand-soft | #ecfdf3 | 品牌浅底（激活态背景/徽章底） |
| --shadow-card | 0 1px 3px rgba(16,24,40,0.06), 0 4px 12px rgba(16,24,40,0.05) | 卡片阴影（柔和双层） |
| --status-seeding | #10b981 | 做种中（深色文字色） |
| --status-downloading | #2563eb | 下载中 |
| --status-checking | #d97706 | 校验/等待 |
| --status-error | #dc2626 | 失败 |

## 字体
- 正文栈：`-apple-system, "Segoe UI", Roboto, "PingFang SC", "Microsoft YaHei", sans-serif`（不引 Google Fonts）
- 等宽栈（hash/大小）：`ui-monospace, SFMono-Regular, Menlo, Consolas, monospace`
- 层级：页面标题 20px/600；卡片标题 15px/600；正文 14px/400；元数据 12px；hash 等宽 12px

## 布局与形状
- 间距基准 8px：8/12/16/24/32
- 圆角：卡片 12px，按钮/输入/徽章 8px，状态点圆形
- 内容最大宽 960px 居中（卡片流不需要超宽），页面 padding 24px
- 卡片间距 16px，同一屏卡片不超过 4 列（响应式 1→2→4）

## Vant 变量覆盖（src/styles/vant-override.css）
```css
:root {
  --van-primary-color: #22c55e;
  --van-success-color: #10b981;
  --van-danger-color: #dc2626;
  --van-warning-color: #d97706;
  --van-background: #f5f6f8;
  --van-background-2: #ffffff;
  --van-text-color: #1a1d21;
  --van-text-color-2: #5c6470;
  --van-text-color-3: #9aa1ac;
  --van-border-color: #eceef1;
  --van-border-radius-md: 8px;
  --van-border-radius-lg: 12px;
  --van-cell-background: #ffffff;
  --van-cell-group-background: transparent;
  --van-field-background: #fafbfc;
  --van-button-primary-background: #22c55e;
  --van-button-primary-border-color: #22c55e;
  --van-dialog-background: #ffffff;
  --van-toast-background: rgba(26,29,33,0.85);
  --van-card-background: #ffffff;
}
```

## 卡片规格（统一）
### 统计卡（仪表盘顶部）
- 白底 12px 圆角 + --shadow-card，padding 16px
- 大数字 28px/600 --text-primary（品牌场景可用 --brand），标签 12px --text-tertiary
- 可选：右上角小趋势（↑/↓ 12px，绿/红）
- 4 张一排（响应式降级 2/1 列）

### 种子/任务卡（列表主体）
- 白底 12px 圆角 + --shadow-card，padding 14px 16px，间距 12px
- 第一行：标题 15px/600（单行省略）+ 右侧状态徽章
- 第二行：hash 等宽 12px --text-tertiary
- 第三行：站点名/大小/做种时间 12px --text-tertiary，右侧操作按钮（ghost）
- 点击整卡可展开详情（van-collapse 或自绘展开区）

### 状态徽章（pill）
- 浅底深字：如做种 `bg #ecfdf5 / text #059669`，下载 `bg #eff6ff / text #2563eb`，校验 `bg #fffbeb / text #d97706`，错误 `bg #fef2f2 / text #dc2626`
- 12px/500 + 6px 8px padding + 9999px 圆角

### 登录页
- 居中卡片 380px：白底 + --shadow-card + 16px 圆角，padding 32px
- 品牌区：🌱 SVG + "SeedPilot" 20px/600 + 副标题 13px --text-tertiary
- 表单字段间距 20px，主按钮全宽 44px 高

### 向导（三步）
- 步骤指示器：14px/600，当前步 --brand（底部横条 4px 圆角），完成步 ✓ 绿，未到 --text-tertiary
- 表单卡片同登录页规格
- "测试连接"按钮：ghost（白底 + 1px #d0d5dd 描边 + 8px 圆角）

## 禁止清单
- 不用暗色 Linear 风（本规范是亮色卡片）
- 不用重渐变/玻璃拟态（可接受 #22c55e→#16a34a 的轻渐变按钮）
- 不用 emoji 装饰业务内容（品牌区除外）
- 不引入新 UI 库（package.json 不变）
- 不用 Vant 的 NavBar/Tabbar 做桌面导航（保留侧栏或顶部栏布局）

## 验收
1. npm run build 无报错
2. 亮色默认，ThemeToggle 保留暗色切换（暗色用 --van-background 系自动适配）
3. 仪表盘/列表/登录/向导四页面全部套用卡片规格
4. 截图对比：无默认 Vant 灰、卡片有层次、状态徽章一眼可读
