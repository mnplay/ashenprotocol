# UI/UX 优化实施计划

## 需求概述

优化 Ashen-Protocol 前端界面布局与交互体验，提升宽屏利用率，统一操作逻辑。

---

## 改进点清单

### 1. Banner 区域重构

**现状问题**：
- 搜索框位于分类标签下方，占用垂直空间

**改进方案**：
- 将搜索框移至 Banner 右侧，与分类标签 `全部` 等保持在同一行
- 采用 Flex 布局：`justify-content: space-between`
- 左侧：标题 + 分类标签
- 右侧：搜索框

**涉及文件**：
- `website/frontend/index.html` - 调整 DOM 结构
- `website/frontend/css/style.css` - 修改 `.banner`、`.category-tabs`、`.search-box` 样式

---

### 2. 侧边栏双 Tab 切换设计

**现状问题**：
- 仅有一个 `AI技能` 按钮，点击后替换整个主内容区
- 工具列表始终显示，与 AI 技能模式切换逻辑不一致

**改进方案**：
- 侧边栏顶部增加两个 Tab 按钮：`工具` / `AI技能`
- 点击 Tab 切换时，侧边栏列表内容相应变化：
  - `工具` Tab：显示工具列表（仅名称，无描述）
  - `AI技能` Tab：显示 AI 技能列表（名称+描述）
- 主内容区保持独立，点击侧边栏项后在主区展示详情

**涉及文件**：
- `website/frontend/index.html` - 修改 sidebar 结构，增加 Tab 按钮
- `website/frontend/css/style.css` - 新增 Tab 切换样式
- `website/frontend/js/app.js` - 重构 `toggleAIMode()` 逻辑，改为 Tab 切换模式

---

### 3. 工具列表简化展示

**现状问题**：
- 工具列表显示名称+描述，信息密度低

**改进方案**：
- `工具` Tab 下的列表仅显示工具名称
- 移除描述字段，采用更紧凑的列表项设计
- 悬停时显示完整描述（tooltip 或展开）

**涉及文件**：
- `website/frontend/js/app.js` - 修改 `renderToolList()` 函数
- `website/frontend/css/style.css` - 调整 `.tool-item` 样式

---

### 4. 主工作区增加"清空"按钮

**现状问题**：
- 工具执行后无法快速清空表单和结果

**改进方案**：
- 在工具详情表单区域增加"清空"按钮
- 位置：执行按钮旁边
- 功能：清空所有表单输入和执行结果区域
- 所有工具统一支持

**涉及文件**：
- `website/frontend/js/app.js` - 修改 `selectTool()` 函数，在表单 actions 区域增加清空按钮
- `website/frontend/css/style.css` - 调整 `.form-actions` 样式，支持多按钮布局

---

### 5. 宽屏布局优化

**改进方案**：
- 侧边栏宽度从 250px 扩展至 320px
- 主内容区自适应剩余空间
- 保持响应式：小屏时恢复堆叠布局

**涉及文件**：
- `website/frontend/css/style.css` - 修改 `.app-container` grid 布局

---

### 6. 视觉与交互优化

| 改进项 | 说明 |
|--------|------|
| Tab 高亮 | 当前选中 Tab 增加底部橙色高亮条 |
| 悬停反馈 | 工具项悬停时左侧增加橙色边框指示 |
| 空状态 | 未选择工具时显示友好引导提示 |
| 独立滚动 | 侧边栏与主内容区独立滚动 |
| 过渡动画 | Tab 切换、工具选择增加 200ms 平滑过渡 |

**涉及文件**：
- `website/frontend/css/style.css` - 新增/修改相关样式

---

## 文件修改清单

| 文件路径 | 修改类型 | 修改内容 |
|----------|----------|----------|
| `website/frontend/index.html` | 编辑 | 调整 banner 和 sidebar DOM 结构 |
| `website/frontend/css/style.css` | 编辑 | 全面调整布局、新增 Tab 样式、优化工具列表 |
| `website/frontend/js/app.js` | 编辑 | 重构 Tab 切换逻辑、简化工具渲染、增加清空功能 |

---

## 实施顺序建议

1. **HTML 结构调整** - 先完成 DOM 骨架调整
2. **CSS 样式更新** - 配合 HTML 调整样式，确保布局正确
3. **JS 逻辑重构** - 最后调整交互逻辑，绑定事件

---

## 验收标准

- [ ] 搜索框与分类标签在同一行显示
- [ ] 侧边栏显示 `工具` / `AI技能` 两个 Tab
- [ ] 切换 Tab 时侧边栏列表内容正确变化
- [ ] 工具列表仅显示名称，无描述字段
- [ ] AI技能列表显示名称+描述
- [ ] 每个工具表单区域有"清空"按钮，功能正常
- [ ] 宽屏下侧边栏宽度为 320px
- [ ] 移动端布局正常，无错乱
- [ ] 所有过渡动画流畅
