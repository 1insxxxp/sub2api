# 图表、代码与日志详细规范

业务指标口径继续由数据层负责，公共组件提供可读容器与交互规则。精确值与未知值规则见 [内容与数据](../content-data.md)。

<a id="pchartframe"></a>
## PChartFrame

图表标题、单位、状态、图例与替代数据框架，不包含图表算法。

### 接口

```ts
type Props = { title: string; unit?: string; range?: string; loading?: boolean; error?: string; description?: string } // loading=false
type Events = { retry: [] }
type Slots = { chart: Slot; legend: Slot; fallback: Slot; actions: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

标题16/24，单位13/20，标题行与图间16。主趋势默认高288、手机224，小图高160，业务可显式设定并测试。坐标留白按真实刻度宽度，不以绝对定位裁字。

| 状态 | 规则 |
| --- | --- |
| default | 标题、单位、范围与图数据一致。 |
| hover | 读数立即出现，无平滑追指针动画。 |
| focus-visible | 键盘能到数据读数或等价表格入口。 |
| pressed | 触摸选点，滚动手势不激活。 |
| selected | 当前点有形状与读数，不只颜色。 |
| disabled | 不适用，缺数据不画假曲线。 |
| readonly | 图表与替代数据可读。 |
| loading | 首次等几何占位，刷新保留旧图与时间戳。 |
| invalid | error区域和重试，图形失败仍有fallback。 |

### 交互与可访问性

图表有名称与摘要，canvas不是唯一数据入口。fallback提供同口径表格/可达明细，不仅“浏览器不支持”。触点/键盘/鼠标读同一准确时间和值。窗口与主题变化按需重绘，卸载释放实例、Observer和事件。

### 响应式与组合

手机减少标签密度而保留数据，主趋势与分组小图轴、单位一致。3D专用收益场景必须逐柱可选、精确读数和二维替代，WebGL丢失可恢复/降级，离屏暂停。

### 示例

```vue
<PChartFrame title="每日余额消耗" unit="USD" :range="rangeLabel" :loading="loading">
  <template #chart><DailySpendChart :points="points" /></template>
  <template #fallback><DailySpendTable :points="points" /></template>
</PChartFrame>
```

### 兼容

预览已导出。现有图表库按页面懒加载，公共入口不静态引入Three.js或Chart.js。图形装饰不改变收益和余额口径。

### 验收

1. 鼠标、键盘、触屏和fallback逐点读数一致，金额遵循两位及小单价例外。
2. 空、0、缺失点、负值与刷新失败表现可区分，主题换后仍清晰。
3. 24个分组图与10次进出页面无遗留canvas/监听，WebGL禁用有可读替代。

<a id="pcodeblock"></a>
## PCodeBlock

只读代码、请求片段或精确文本，不作为富文本HTML执行入口。

### 接口

```ts
type Props = { code: string; language?: string; wrap?: boolean; copyable?: boolean; label: string; copyLabel?: string; lineNumbers?: boolean; maxHeight?: number } // text,false,true,false
type Events = { copied: []; error: [error: Error] }
type Slots = Record<string, never>
type Methods = { selectAll: () => void; scrollToEnd: () => void }
```

copyable=true时必传copyLabel。语言名仅用于已登记高亮，不动态从未知地址加载脚本。maxHeight为正数时设置代码滚动区的像素上限，不限制内容量。

### 视觉与状态

等宽13/20，内边距12，圆角6，surfaceMuted。终端深色属于PLogViewer，代码块随主题。最大宽100%，默认局部横滚，wrap时保留换行并对长词断行。

| 状态 | 规则 |
| --- | --- |
| default | pre/code按文本转义，不执行HTML。 |
| hover | 复制按钮反馈，不隐藏唯一复制入口。 |
| focus-visible | 可滚动容器和复制按钮可见焦点。 |
| pressed | 仅复制动作反馈。 |
| selected | 原生文本选区。 |
| disabled | 不适用。 |
| readonly | 默认只读。 |
| loading | 内容由父层明确加载，不以空字符串冒充未就绪。 |
| invalid | 高亮失败回退纯文本，内容不丢失。 |

### 交互与可访问性

label说明代码用途，行号aria-hidden且不进入复制结果。复制原code不含语言标题/行号。已脱敏数据才传入，禁止复制原始错误绕过清洗。

增量纯文本可由调用方在内容更新并完成渲染后显式调用 `scrollToEnd()`。此方法只滚动代码区，不移动键盘焦点。组件不自动订阅请求或持续抢占用户滚动，长期日志继续使用 PLogViewer。

### 响应式与组合

长行只局部横滚，键盘可到末尾。高度由容器显式约束，巨大文档用已有下载/分段能力，不一次创建无限DOM。

### 示例

```vue
<PCodeBlock :code="safeRequestExample" language="json" label="请求示例" copy-label="复制示例" />
```

### 兼容

已有预览实现，默认纯文本，不启用高亮。复制使用 Clipboard API，失败事件交给调用方处理。现有命令示例中的换行与shell转义完整保留，不把换行格式化成不可执行内容。

### 验收

1. 含script、HTML和ANSI文本不能执行或注入颜色DOM。
2. 复制得到原文本，无行号、标题和额外空格。
3. 320px长行局部滚动，主题和文字放大下可读取末尾。

<a id="plogviewer"></a>
## PLogViewer

实时验收与任务的固定高度日志，按发生顺序向下追加。

### 接口

```ts
type Entry = {
  id: string; time: string; level: 'info' | 'success' | 'warning' | 'error'
  message: string; metric?: string; purpose?: string
  observed?: string; analysis?: string; conclusion?: string
}
type Props = {
  entries: Entry[]; running: boolean; follow?: boolean // true
  height?: number; label: string; pausedLabel: string; followLabel: string
  completedLabel?: string; error?: string
}
type Events = { 'update:follow': [follow: boolean]; 'load-earlier': [] }
type Slots = Record<string, never>
type Methods = { scrollToEnd: () => void }
```

height未传桌面384、手机320。entry.id稳定且唯一，日志顺序由数据层确定，相同id更新原条，不再追加一份。

### 视觉与状态

限定终端内使用dark主题的canvas、text、textSecondary、success、warning、danger、info语义变量，实际值从当前tokens读取。实现引用变量，不能在页面重复写色值。该显式暗色表面是已登记例外，外层弹窗仍随主题。等宽13/20、内边距12、圆角6，长行换行，时间与级别固定前缀，不画重复表头。

| 状态 | 规则 |
| --- | --- |
| default | 空时“等待任务开始”，运行/结束文字明确。 |
| hover | 不改变行尺寸或背景整体亮度。 |
| focus-visible | 内滚区域、跟随入口有可见环。 |
| pressed | 仅恢复跟随/加载更早动作反馈。 |
| selected | 原生文本选择，选中文本时不强制滚到底。 |
| disabled | 不适用。 |
| readonly | 日志只读可复制，不能编辑历史。 |
| loading | running表示真实任务状态，新条批次追加。 |
| invalid | 日志传输失败与样本失败区分，保留已有结果。 |

### 交互与可访问性

每40ms最多提交一批显示更新，淡入100ms，不逐字打字或延迟真实进度。已贴底且follow=true才滚到底，用户向上滚/选择文本后请求follow=false，显示“新日志N条/回到底部”。虚拟化可见DOM目标500行，完整证据由现有报告/加载/导出保留，不静默截断。日志role=log时aria-live=off，独立status只播报节流里程碑和结束。

### 响应式与组合

高度为目标上限并受可视视口约束，最低空间不足允许外层滚动，不挤掉关闭/取消。每项检测输出用途、观测、分析、结论，缺失指标明确不可评估，重复账号模型元数据只在上下文显示一次。

### 示例

```vue
<PLogViewer :entries="safeEntries" :running="running" v-model:follow="follow" label="渠道验收日志" paused-label="已暂停跟随" follow-label="回到底部" completed-label="检测已结束" />
```

### 兼容

规划组件。保留当前验收按下方追加、实时进度、脱敏和任务后台执行行为，不恢复用户已移除的历史/对比UI。DOM窗口不是任务数量或业务并发限制。

### 验收

1. 高频追加、累计同id更新和乱序到达处理后无重复行，顺序符合数据规则。
2. 向上查看和选择文字不被拉到底，恢复跟随一次到末尾，减少动态无入场动画。
3. 500行可见窗口和完整历史均可达，结束、取消、连接失败可区分且无敏感原始错误。
4. 手机固定高度不撑爆弹窗，用户纵向滚动和内部滚动无互相抢夺。
