# SeedPilot UI 改造计划（桌面端优先 · 响应式卡片）

> 现状：Vue3 + Vant4 + chart.js。响应式骨架已有（App.vue 侧栏/Tabbar、theme.css 亮暗主题、sp-cards/sp-table 双形态），但**桌面端观感差**：Vant 默认蓝、弱阴影、信息密度低、页面是"放大的移动端"。
> 目标：**桌面端（≥1024px）做深做密**——表格优先、多栏布局、紧凑组件、专业工具感；移动端保持卡片流。品牌绿 #22c55e 贯穿，逻辑层（api/composables/i18n/路由）零改动。

---

## 0. 文件地图

| 文件 | 动作 |
|---|---|
| `web/src/styles/theme.css` | 重写（tokens + Vant 映射 + 桌面密度变量） |
| `web/src/App.vue` | 桌面侧栏增强（分组/版本号），微调 |
| `web/src/components/ResultTable.vue` | 桌面表格规格化 |
| `web/src/components/LoginPanel.vue` | 居中卡片 |
| `web/src/components/TrendChart.vue` | 配色同步 |
| `web/src/pages/Dashboard.vue` | 桌面两栏布局 + 统计卡 5/3/2 |
| `web/src/pages/Torrents.vue` | 桌面表格扩展列（重点） |
| `web/src/pages/Wizard.vue` `Settings.vue` | 表单桌面化（密度/分栏） |
| `web/src/pages/Nodes.vue` | 桌面表格化 |
| 其余（api/composables/i18n/router） | 不动 |

---

## 1. 设计 Tokens（theme.css 重写）

### 1.1 色彩
```css
:root {
  --sp-bg: #f5f6f8;            --sp-card: #ffffff;
  --sp-inset: #fafbfc;         --sp-thead: #f7f8fa;
  --sp-text: #1a1d21;          --sp-text-sub: #5c6470;   --sp-text-3: #9aa1ac;
  --sp-primary: #22c55e;       --sp-primary-hover: #16a34a;  --sp-primary-soft: #ecfdf3;
  --sp-success: #10b981;       --sp-danger: #dc2626;     --sp-warning: #d97706;  --sp-info: #2563eb;
  --sp-border: #eceef1;        --sp-sidebar: #ffffff;
  --shadow-card: 0 1px 3px rgba(16,24,40,.06), 0 4px 12px rgba(16,24,40,.05);
  --shadow-card-hover: 0 2px 6px rgba(16,24,40,.08), 0 8px 20px rgba(16,24,40,.08);
  --radius-card: 12px;         --radius-btn: 8px;
  /* 桌面密度（≥1024px 生效，见 §2.5） */
  --density-row-h: 40px;       --density-font: 13px;     --density-pad: 12px 16px;
}
html[data-theme="dark"] {
  --sp-bg: #0f1419; --sp-card: #1b2127; --sp-inset: #141a20; --sp-thead: #20262d;
  --sp-text: #e8eaed; --sp-text-sub: #8a9099; --sp-text-3: #626a73;
  --sp-primary: #34d399; --sp-primary-soft: rgba(52,211,153,.12);
  --sp-border: #2a323b; --sp-sidebar: #161c22;
  --shadow-card: 0 1px 3px rgba(0,0,0,.4); --shadow-card-hover: 0 4px 12px rgba(0,0,0,.5);
}
```

### 1.2 Vant 映射补全
```css
:root {
  --van-primary-color: var(--sp-primary);     --van-success-color: var(--sp-success);
  --van-danger-color: var(--sp-danger);       --van-warning-color: var(--sp-warning);
  --van-background: var(--sp-bg);             --van-background-2: var(--sp-card);
  --van-text-color: var(--sp-text);           --van-text-color-2: var(--sp-text-sub);
  --van-text-color-3: var(--sp-text-3);       --van-border-color: var(--sp-border);
  --van-cell-background: var(--sp-card);      --van-cell-group-background: transparent;
  --van-field-background: var(--sp-inset);    --van-dialog-background: var(--sp-card);
  --van-popup-background: var(--sp-card);     --van-radius-md: var(--radius-btn);
  --van-radius-lg: var(--radius-card);
}
```

## 2. 组件规格

### 2.1 统一卡片 `.sp-card`（描边+阴影双层，暗色也有层次）
```css
.sp-card { background: var(--sp-card); border: 1px solid var(--sp-border);
  border-radius: var(--radius-card); box-shadow: var(--shadow-card);
  padding: 16px; transition: box-shadow .2s, transform .2s; }
.sp-card:hover { box-shadow: var(--shadow-card-hover); }
```

### 2.2 状态徽章 `.sp-badge`（浅底深字 pill，暗色反色）
seeding 绿 / downloading 蓝 / checking 黄 / error 红 / idle 灰（背景 --sp-xxx-soft 系，暗色 rgba 12% 底 + 亮色文字），前带 6px 状态圆点。

### 2.3 统计卡（Dashboard）
白卡 + 26px/700 大数字 + 12px 标签，网格 5 列（≥1024）/ 3 列（768-1023）/ 2 列（<768）。

### 2.4 桌面表格 `.sp-table`（桌面主形态，重点）
```css
.sp-table { background: var(--sp-card); border: 1px solid var(--sp-border);
  border-radius: var(--radius-card); overflow: hidden; }
.sp-table-head { position: sticky; top: 0; z-index: 2; background: var(--sp-thead);
  font-size: 12px; color: var(--sp-text-sub); font-weight: 600; }
.sp-row { display: grid; gap: 12px; align-items: center;
  border-top: 1px solid var(--sp-border); transition: background .15s; }
.sp-row:hover { background: var(--sp-inset); }
/* 行内 hover 操作（复制 hash 等）：默认 opacity 0，行 hover 显示 */
.row-ops { opacity: 0; transition: opacity .15s; }
.sp-row:hover .row-ops { opacity: 1; }
```
> 桌面上**表格是主形态**（信息密度核心），卡片流只服务移动端。

### 2.5 桌面密度覆盖（≥1024px，theme.css 底部）
```css
@media (min-width: 1024px) {
  .sp-row { min-height: var(--density-row-h); padding: var(--density-pad); }
  .sp-table-head { padding: 10px 16px; }
  /* Vant 组件桌面紧凑化 */
  .van-button--default, .van-button--primary { height: 32px; padding: 0 14px; font-size: 13px; }
  .van-cell { padding: 10px 16px; font-size: 13px; }
  .van-field__label { font-size: 13px; }
}
```
> 桌面按钮 32px、cell 10px 内边距、正文 13px——密度接近 Linear/Stripe 管理后台。

## 3. Phase 1 — 主题系统
- [ ] 重写 theme.css（§1 + §2.5 密度覆盖）
- [ ] App.vue 侧栏：分组标题（"概览"：仪表盘/向导；"管理"：种子/设置/节点）+ 底部版本号 12px --sp-text-3
- [ ] 验证：桌面打开首页，蓝消失、卡片 12px 圆角、按钮 32px 高、暗色正常

## 4. Phase 2 — 桌面组件（ResultTable / TrendChart）
- [ ] ResultTable：桌面表格按 §2.4（粘性表头、行 hover、状态徽章、hover 复制 hash）；移动卡片 .sp-card
- [ ] TrendChart：绿/红数据线，网格线 rgba(127,127,127,.12)，暗色文字 --sp-text-sub
- [ ] 验证：种子结果页桌面表格密度达标

## 5. Phase 3 — 页面细节（桌面重点）

### 5.1 Dashboard — 桌面两栏布局
```
≥1024px：grid 1fr 320px
  左（主）：统计卡 5 列一行 → 趋势图（高度 260px）
  右（侧）：操作卡（立即辅种/上次运行/调度间隔）→ 最近任务 mini 列表
768-1023：单栏顺序堆叠
<768：统计卡 2 列 + 其余堆叠（现状）
```
- 操作卡内容：运行按钮（primary 全宽）+ 上次运行时间 + 下次调度倒计时（如有 API）
- 最近任务：5 条 mini 行（标题省略 + 状态徽章 + 时间），"查看全部"链到 /torrents

### 5.2 Torrents — 桌面表格扩展列（本版最大改动）
```
列布局（≥1024px）：名称(1fr) | hash(240px 等宽) | 下载器(140px) | 大小(100px) | 状态(110px) | 更新时间(150px) | 操作(80px)
- 名称：15px/600 单行省略，hover 显示完整 title
- hash：12px 等宽 --sp-text-3，hover 出"复制"小按钮（.row-ops）
- 状态：.sp-badge
- 更新时间：13px --sp-text-sub，toLocaleString
- 操作：展开详情图标（van-icon arrow-down），点击整行展开详情区（hash 全量 + 保存路径）
<768px：保持卡片流（标题+徽章+hash 行）
```
- 工具栏：左侧更新时间提示，右侧"刷新"按钮 + 搜索框（van-search 桌面化 32px 高，如数据量大）

### 5.3 Wizard / Settings — 表单桌面化
- 表单卡片：居中 640px 宽 .sp-card，内 padding 24px
- label 左对齐（van-field label-width 90px），字段间距 18px
- 步骤指示器：当前步 --sp-primary 4px 横条，完成 ✓，未到 --sp-text-3
- 测试连接/保存按钮：桌面 32px 高，primary 绿
- Settings 若有多组（下载器/站点/调度）：用 van-tabs 分页签，桌面靠左

### 5.4 Nodes — 桌面表格化
- 列：节点名(1fr) | 在线状态(徽章) | 地址(等宽) | 最后同步时间(150px)
- <768px：卡片流（每节点 .sp-card）

### 5.5 LoginPanel
- 居中 .sp-card 380px，padding 32px，圆角 16px
- 品牌区：logo/🌱 SVG + SeedPilot 20px/600 + 副标题 13px --sp-text-3

## 6. Phase 4 — 验收（桌面为第一优先级）
- [ ] `npm run build` 无报错
- [ ] **≥1280px 桌面截图对比**：信息密度显著提升（对比改前同页面）
- [ ] 1024px / 768px / <640px 三断点无布局错乱
- [ ] 表格粘性表头、行 hover、hash 复制交互正常
- [ ] 亮暗双主题无纯白文字/纯黑描边问题；全局无 #1989fa 残留
- [ ] 桌面按钮/输入 32px 紧凑规格生效

## 7. opencode 执行建议
1. 本文件放 `web/UI-PLAN.md`，按 Phase 顺序执行，**逐个 Phase 提交**（`ui(theme): ...`）
2. 每 Phase `npm run build` 验证；改前截桌面首页/种子页，改后同角度对比
3. 不动：api.js / composables / i18n / router；不新增依赖
4. 桌面调试用 1280×800 视口；暗色也要过一遍
