# 标记与读数详细规范

格式化规则统一见 [内容与数据](../content-data.md)，值与权限由业务层提供，组件不得重算账务。

<a id="pbadge"></a>
## PBadge

属性标签，例如协议、分组类别。无点击行为。

### 接口

```ts
type Props = { tone?: Tone; size?: 'compact' | 'default' } // neutral,default
type Events = Record<string, never>
type Slots = { default: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

默认字号 12/18、内边距 2×6，compact 0×4，圆角 4，语义 Soft 底色。标签可以换行，不使用胶囊形文字块。

| 状态 | 规则 |
| --- | --- |
| default | 低强调属性文字，颜色不代表未传入的业务结果。 |
| hover | 不适用，无按钮底色反馈。 |
| focus-visible | 不适用，不进 Tab。 |
| pressed | 不适用。 |
| selected | 不适用，需要筛选用选择控件。 |
| disabled | 不适用，停用为标签文案。 |
| readonly | 静态内容本身只读。 |
| loading | 不适用。 |
| invalid | 不适用。 |

### 交互与可访问性

默认 span，不设 button role，不添加 aria-live。长标签完整内容可从详情取得，Tooltip 不能是触屏唯一阅读方式。

### 响应式与组合

标签组 flex-wrap，间距 4，超多标签允许摘要和“更多 N 项”独立按钮。不得逐个嵌套卡片。

### 示例

```vue
<PBadge tone="neutral">Gemini 原生</PBadge>
```

### 兼容

预览已导出。原有可关闭/可选标签应迁移到对应组合控件，不往静态 Badge 填 click。

### 验收

1. 长中英文标签在卡片中换行，不挤出操作区。
2. 六种 tone 的文字对比与主题正确，静态标签不进 Tab。
3. 多标签摘要不丢失可访问详情和完整数据。

<a id="pstatusbadge"></a>
## PStatusBadge

表示业务明确判定的单一状态，值到 tone 映射归业务。

### 接口

```ts
type Props = { label: string; tone?: Tone; icon?: IconName; dot?: boolean } // neutral,true
type Events = Record<string, never>
type Slots = Record<string, never>
type Methods = Record<string, never>
```

dot 与 icon 同传时 icon 优先，默认状态点 6，不使用闪烁。

### 视觉与状态

文字 12/18，图文间距 6，中性默认，状态色只用于点/图标与少量文字。保留可读 label。

| 状态 | 规则 |
| --- | --- |
| default | label 与 tone 一致，不自动推断。 |
| hover | 不适用，状态解释采用独立 Popover 触发器。 |
| focus-visible | 不适用。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不适用，“已停用”通常 neutral。 |
| readonly | 静态读数。 |
| loading | “查询中”来自父层，不能循环脉冲代替文字。 |
| invalid | 未知状态使用 neutral 和明确未知文字。 |

### 交互与可访问性

默认无 live region，批量实时表格不逐格播报。颜色之外始终有文字，可选 icon 作为装饰，状态改变不抢焦点。

### 响应式与组合

手机身份行右侧允许换行，名称区 min-width=0。需要详情时使用旁边按钮，不把整个静态标记伪装按钮。

### 示例

```vue
<PStatusBadge label="未调用" tone="neutral" />
```

### 兼容

预览已导出。现有 429、空回、停用和成功率统计规则不由组件更改。

### 验收

1. 未调用显示灰色且文字明确，不被默认值显示健康。
2. 长状态文字在 320px 可读，颜色关闭仍能区分。
3. 批量状态更新不产生多余焦点变化或逐项播报。

<a id="pstat"></a>
## PStat

单个指标及其上下文，值由业务格式化。

### 接口

```ts
type Props = {
  label: string; value: string | number | null; unit?: string; loading?: boolean
  animated?: boolean | 'updates'; formatValue?: (value: number) => string
  trend?: { text: string; direction: 'up' | 'down' | 'flat'; tone: Tone }
  description?: string
}
type Events = Record<string, never>
type Slots = { help: Slot }
type Methods = Record<string, never>
```

loading 默认 false，null 显示统一未知占位，0 必须保留。

`animated` 默认关闭。传 `true` 时首次从零滚动，传 `'updates'` 时首次静态展示，之后仅在格式化读数变化时滚动。传入有限数值和 `formatValue`，不要预先拼为字符串。格式化函数负责币种、精度和负号，组件不修改原始数据；字符串仍静态展示。

### 视觉与状态

标签 13/20，值 26/34 字重 600，紧凑区域 22/30，tabular-nums。单位 13/20。无单独装饰背景，独立重复指标可用统一表面。

| 状态 | 规则 |
| --- | --- |
| default | 一个明确指标、单位与口径。 |
| hover | 不适用，不能整个指标悬浮放大。 |
| focus-visible | 帮助入口独立聚焦。 |
| pressed | 不适用。 |
| selected | 不适用，筛选动作另设按钮。 |
| disabled | 不适用。 |
| readonly | 只读值可选择。 |
| loading | 等几何占位，不用 0 代替。 |
| invalid | 缺失显示未知，错误说明由区域提供。 |

### 交互与可访问性

趋势上升不默认成功，tone 由业务给出。值、币种和时间范围共同可读。不要通过 animated counter 逐帧播报或延迟真实结果。

变化的数字从右向左按位匹配，增长上滚、减少下滚，进位和借位不移动小数点，符号不滚动。目标文字立即可读、可选，装饰滚轮从辅助技术隐藏。减少动态时直接显示最终值；快速更新以最新读数为准，动画结束不发起请求。

工作区余额只在顶栏显示。`HeaderBalance` 配 16px 钱包图标，金额使用 14px/20px、600、等宽数字，保留两位小数；图文间距 6px。小于 768px 时改为 13px/20px、间距 4px；小于 360px 时隐藏装饰图标，不截断金额。标签保留给读屏和悬停。首次可见时入场一次，余额变化时按增减方向逐位滚动，减少动态时直接更新。切页与重新展开侧栏不重播。

### 响应式与组合

手机每行一至两项，最长金额测试后确定，字不缩到辅助字号。需要更多精度放详情，复制原值不受两位展示影响。

### 示例

```vue
<PStat label="余额消耗" :value="formattedSpend" unit="USD" :loading="loading" />
<PStat label="余额" :value="balance" animated="updates" :format-value="n => '$' + n.toFixed(2)" />
```

### 兼容

预览已导出，trend/description 需核对。在线充值余额、白名单及黑名单口径保留在后端，不通过 Stat 调整金额。

### 验收

1. null、0、负数与极小单价展示不同，显示精度不改变复制值。
2. 长金额、币种和趋势在手机无重叠，读屏能理解时间范围。
3. 刷新保留旧值与更新时间，不把金额动画当成实际变动。
4. 验证 9.99 → 10.00 → 9.98、同显示精度不重播、快速变更和减少动态模式，滚动期间行高不变。

<a id="pmetriccard"></a>
## PMetricCard

同一层级的重复指标共用卡片外观，数值由 PStat 和业务层提供。不作为整页容器，不嵌套指标卡。

### 接口

```ts
type Props = { icon: IconName; accent?: 'brand' | 'info' | 'violet' | 'green' | 'amber' | 'muted' }
type Events = Record<string, never>
type Slots = { default: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

默认 brand。右上角标记 28px，单色图标 16px；中性表面、细边线、8px 圆角。读数使用等宽数字。图标、浅底和少量重要数值可用强调色，信息不依赖颜色。

| 状态 | 规则 |
| --- | --- |
| default | 首项为 PStat，单位和辅助行与数值分开。 |
| hover | 仅内部操作响应，不抬升卡片。 |
| focus-visible | 仅按钮等操作接收焦点。 |
| pressed | 容器无按下反馈。 |
| selected | 容器不表达选中。 |
| disabled | 只禁用对应操作，读数仍可见。 |
| readonly | 金额允许选取。 |
| loading | PStat 占位或页面骨架，不用 0 表示加载中。 |
| invalid | 错误和负数保留业务含义。 |

### 交互与可访问性

图标仅作装饰，不重复播报。按钮单独命名并关联帮助信息，容器不进入 Tab 序列。

### 响应式与组合

按内容宽度排布：宽屏四列，855px 及以下两列，图标底板 24px，内间距 12px。350px 及以下进一步收紧。长标题、货币及明细允许换行，不挡操作。

### 示例

```vue
<PMetricCard icon="creditCard"><PStat label="余额" :value="formattedBalance" /></PMetricCard>
```

### 兼容

已导出。适用于用户仪表盘及邀请返利；不改变其他 PStat 的外观、动画、换算和格式化。

### 验收

1. 浅深主题下读数清晰，首行标签不压图标。
2. 在 320px、440px 和桌面检查列对齐、长金额、零值和负值。
3. 简洁模式不显示余额；返利转入保持原有资格限制。

<a id="pavatar"></a>
## PAvatar

用户或实体的识别辅助，不作为权限或身份认证凭据。

### 接口

```ts
type Props = { src?: string; name: string; size?: 20 | 24 | 32 | 40 | 48; decorative?: boolean; fallback?: string; fallbackStyle?: 'initials' | 'pattern' } // 32,true
type Events = { error: [] }
type Slots = Record<string, never>
type Methods = Record<string, never>
```

### 视觉与状态

固定正方尺寸，图片 object-fit=cover，预留尺寸防位移。默认 `initials` 回退一至两个字符。`pattern` 使用本地网点纹理，供[侧栏底部账户行](navigation.md#侧栏底部账户行)等紧凑身份入口使用。

| 状态 | 规则 |
| --- | --- |
| default | 有效图片或中性 fallback。 |
| hover | 不适用。 |
| focus-visible | 不适用，若为菜单触发器外包按钮。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不适用。 |
| readonly | 静态内容。 |
| loading | 保持同尺寸 fallback，完成后替换。 |
| invalid | 图片失败回退一次，不循环重新请求。 |

### 交互与可访问性

旁边已有 name 时 img alt=""，decorative=false 时 alt=name。外部 URL 经过既有资源策略，不能为首字母头像上传姓名到外部服务。

### 响应式与组合

头像不压缩，身份文字可换行。账号列表通常 32，手机记录仍保留主要名称信息，头像不能替代标签。

### 示例

```vue
<PAvatar :src="profile.avatar" name="演示用户" :size="32" />
<PAvatar :src="profile.avatar" name="演示用户" :size="20" fallback-style="pattern" />
```

### 兼容

预览已导出。DefaultUserAvatar 的品牌角色资源仍由原领域组件管理。更换 src 时恢复加载，原地址失败后只回退一次。

### 验收

1. 404 图片仅一次 error 并稳定显示 fallback。
2. 旁边名称不重复朗读，无外部头像生成调用。
3. 图片加载前后尺寸不变，长名称不撑宽卡片。

<a id="psecrettext"></a>
## PSecretText

已授权秘密字段的遮罩、显隐和复制入口，前端遮罩不代替服务端权限。

### 接口

```ts
type Props = {
  value?: string; masked?: boolean; revealable?: boolean; copyable?: boolean
  label: string; revealLabel?: string; hideLabel?: string; copyLabel?: string
}
type Events = { 'update:masked': [masked: boolean]; reveal: []; copied: []; error: [error: Error] }
type Slots = Record<string, never>
type Methods = Record<string, never>
```

masked 默认 true，revealable/copyable 默认 false。权限不足不传 value。value 未提供时 reveal 只表示请求父层授权取值。

### 视觉与状态

等宽字，固定八个遮罩点或业务允许的固定前后缀，不能泄漏原值长度。图标按钮独立 44 触控，明文可局部换行。

| 状态 | 规则 |
| --- | --- |
| default | 默认遮罩，无 title、data-* 或隐藏文本明文。 |
| hover | 仅显隐/复制按钮反馈。 |
| focus-visible | 操作独立聚焦并有名称。 |
| pressed | 一次显隐请求或复制。 |
| selected | 显隐按钮用 aria-pressed 表达当前可见。 |
| disabled | 权限不足没有可操作入口。 |
| readonly | 明文展示允许选择复制，是否 copyable 仍由权限控制。 |
| loading | 授权取值由父层显示忙碌，不显示假明文。 |
| invalid | 获取失败保留遮罩与安全错误。 |

### 交互与可访问性

用户显式动作才能揭示/复制原值。失焦不强制立刻隐藏导致复制中断，页面隐藏、退出路由或业务撤权时恢复遮罩并清理临时明文。不得写入日志、分析、浏览器历史或持久存储。

### 响应式与组合

窄屏按钮固定于值旁，完整内容在已授权详情可见，不把秘密塞进 Tooltip。生产密钥不用于组件样例。

### 示例

```vue
<PSecretText :value="authorizedSecret" v-model:masked="masked" label="钱包访问令牌" :revealable="canReveal" reveal-label="显示令牌" hide-label="隐藏令牌" />
```

### 兼容

规划组件。既有权限决定是否从后端取秘密，不为了统一组件一次加载所有原始令牌。服务端若只返回遮罩值，不把遮罩内容当作原值复制。

### 验收

1. 未授权 DOM、title、aria 和事件中无秘密，复制入口不存在。
2. 揭示后切页/撤权/隐藏窗口恢复遮罩，日志和存储无明文。
3. 复制失败不会泄漏 value 到错误对象或通知，键盘名称明确。

<a id="pdescriptionlist"></a>
## PDescriptionList

对象详情的键值说明，保留标签和值的关联。

### 接口

```ts
type Item = { key: string; label: string; value: string | number | null; span?: 1 | 2 }
type Props = { items?: Item[]; columns?: 1 | 2; labelWidth?: 'auto' | 'fixed' } // 1,auto
type Events = Record<string, never>
type Slots = { default: Slot; value: Slot<{ item: Item }> }
type Methods = Record<string, never>
```

items 与 default 插槽二选一。default 必须提供有效 dt/dd 结构，不能任意嵌套表单。

### 视觉与状态

dt 13/20 次级，dd 14/22 主色，项间距 12，两列列距 24。固定标签宽 120，空间不足改上下，长标识可换行。

| 状态 | 规则 |
| --- | --- |
| default | dl/dt/dd，0 与未知不同。 |
| hover | 不适用。 |
| focus-visible | 内部复制或链接独立聚焦。 |
| pressed | 不适用。 |
| selected | 原生文本选择。 |
| disabled | 不适用。 |
| readonly | 默认只读。 |
| loading | 区域骨架或未知占位，不能输出 0。 |
| invalid | 单项无效显示业务允许的说明，不影响其他字段。 |

### 交互与可访问性

没有虚构 grid role。顺序按 DOM 保持标签紧接值，不能 CSS 重排后读屏错位。权限外字段不进入 items。

### 响应式与组合

低于 640px 单列，上下标签默认。双列只放短字段，长错误、映射和地址 span=2。不要每个键值各包卡片。

### 示例

```vue
<PDescriptionList :items="accountDetails" :columns="2" />
```

### 兼容

规划组件。原详情全部可见字段有去向，不能为了两列整齐删除未知或长值。

### 验收

1. 0、null、空字符串分别按数据口径显示。
2. 长模型名和长错误在 320px 换行，标签和值阅读顺序正确。
3. 未授权字段不渲染，复制使用原值且仍遵守脱敏策略。
