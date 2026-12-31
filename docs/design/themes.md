# 主题与色盘

详细规范 1.3.0，预览实现 0.4.0。按[首页视觉基准](brand-language.md)采用 Vercel 风格的黑白中性色结构与反色主操作。默认 `blue` 色盘保留兼容性，浅色以主题蓝、深色以荧光绿作为少量强调。成功状态跟随当前主题强调色，信息、警告和危险继续承担独立语义表达，传送弹窗与页面共用同一组变量。

## 视觉方向

插画使用圆端细线、平面物件与少量强调填充，六个状态场景保留各自可识别的标记。品牌图采用客户端、网关与服务端的正面连接示意。文字、金额、表格、表单使用已有字体和对齐规则。静态工作区保持中性实色表面、细边框和单线分区，菜单与模态保留必要投影。

## 预设

| 标识 | 名称 | 浅色强调 | 深色强调 |
| --- | --- | --- | --- |
| blue | 蓝绿，默认 | #2459c4 | #b6f542 |
| teal | 青绿 | #006c62 | #63e1c8 |
| coral | 珊瑚 | #ac3d50 | #ffa3b1 |
| graphite | 石墨 | #434d5c | #c5cdd9 |

每套色盘都有 light / dark。没有偏好时使用 `blue` 色盘和 light 模式。浅色页面背景采用蓝白渐变，普通内容面继续使用中性色；交互选中、当前页、筛选项、表格行、复选框和开关采用中性色。强调色只用于小面积链接、品牌图形、键盘焦点及图表首条系列。明确选过其他色盘后恢复该选择。当前提供经过对比度检查的四套预设，未开放任意 HEX 输入。后续新增自定义颜色需一并推导悬停、浅底、焦点、RGB 通道、反色文字和深色值，通过同样的对比度检查。

## 浅色蓝白渐变

`day-sky.css` 使用 `tokens.json` 的 `public.sky.light`，不跟随强调色盘，不加载云图、纹理或天空动画。工作区与公开数据页用 178° 的单层渐变，从顶栏高度处的浅蓝白（`content`，`#f3f7fe`）经 `#f5f9ff` 过渡至冷白 `#f8fafd`。桌面渐变在 460px 处结束，手机工作区在 340px 处结束，余下长页面保持冷白，白色卡片和表格独立承载数据。首页和认证页从 `#f2f7ff` 经 24svh 处的雾蓝（`zenith`，`#ebf3ff`）过渡至 92svh 处的白色。

页面外层透出渐变。`canvas` 仍然是实色后备和表格隔行色，卡片、输入框、吸顶工具栏、浮层保持独立实底。深色、打印和系统强制颜色模式不绘制渐变。自定义首页、状态截图模式不接入装饰层。

## 变量与作用域

`tokens.themes` 是默认的完整变量，`tokens.palettes` 是其余色盘的有限覆盖。仅允许覆盖 brand、brandHover、onBrand、brandRgb、brandSoft、focus、chart1。primary、onPrimary、primaryHover、warning、danger、info、正文和工作面保持独立；默认 success 与 brand 同步，用于把正向状态统一到浅色蓝、深色荧光绿。珊瑚色盘的危险操作仍带明确文案及图标。厂商原标识、用户内容和已授权角色不重着色。

模型状态页的信号格、图例和气泡圆点统一使用 `statusSuccessSignal`、`statusWarningSignal`、`statusDangerSignal` 和 `statusUnratedSignal`。浅色主题固定为绿 `#3ab981`、黄 `#f9bf23`、红 `#ef4444`、灰 `#cbd5e1`，不跟随品牌色盘。深色主题保留原有信号色，未评估信号按正文色 14% 与所在表面混合。状态文字和其他页面的通用成功色不使用这组信号色。

生成 CSS 只作用于 `.passion-ui`。根容器的 `data-theme` 控制浅深，`data-palette` 控制预设。通常使用页面内根容器，浮层放在相应容器下继承变量，跨容器传送须携带两项属性。多个独立容器可使用不同外观。省略或无效 palette 使用蓝色，省略或无效 theme 使用浅色。

用户与管理员共用 `AppLayout`。挂载期间 `useWorkspaceDesignScope` 在 html 上启用 `.workspace-console-theme.passion-ui` 和外观属性，以覆盖传送到 body 的菜单和弹窗。卸载后恢复原属性。`workspace-shell.css` 保留浏览器根字号，单独为框架设置正文字号，以免缩小旧控件的 rem 尺寸。`admin-passion.css` 只在 `html.admin-console-theme.passion-ui` 下适配管理端旧控件，保留业务状态色。独立状态站和首页不启用工作台作用域。范围见[页面迁移台账](page-migrations.md)。

工作区沿用参考站的尺寸、排版、导航交互和当前路由样式。浅色顶栏使用 110° 的不透明渐变，从左侧 `#f2f7ff` 经 `#f7faff` 向右渐白。桌面侧栏（展开或收起）和移动抽屉从 `#f7faff` 在 300px 内渐白，底部账户区从 `#f5f9ff` 渐白，账户菜单保留实底。`canvas`（`#fafbfd`）用于中性后备底色和表格隔行。卡片、表格和输入控件用 `surface`（`#ffffff`），弹层保留独立的 `surfaceRaised`。弱化分区采用 `surfaceMuted`（`#f5f8fc`），分隔线 `#e4eaf2`、选中底 `#eaf0f8`、悬停底 `#f1f5fb`，主次文字分别为 `#182234` 和 `#526279`。四套强调色均不得覆盖这些基础值。深色工作区采用中性黑色画布、分层黑色表面、灰色边框和正文。主要命令仍使用黑白高对比；当前选择使用中性 `active` 表面和正文色，品牌强调色仅用于小面积链接、图标、焦点、成功信号和图表首系列。普通输入框焦点边界仍使用中性灰，错误边界独立使用危险色。信息、成功、警告、危险颜色继续读取语义变量。

手机浅色工作区（宽度小于 768px）的顶栏高 56px，沿用不透明渐变背景与 `borderSubtle` 细线，滚动时内容不得透出。嵌套主题根与传送面板使用与桌面相同的正文、边框和选中态。触控区至少 44px，输入框白底和边框仅绘制在视觉区域。工具区需要框定时用单层白底和细线，内部以间距分组。

```vue
<script setup lang="ts">
import { PThemePicker, usePassionTheme } from '@/components/passion'
const { palette, mode } = usePassionTheme({ key: 'passion-ui.appearance.v1' })
const options = [
  { value: 'blue', label: '蓝色' }, { value: 'teal', label: '青绿' },
  { value: 'coral', label: '珊瑚' }, { value: 'graphite', label: '石墨' }
] as const
</script>

<template>
  <div class="passion-ui" :data-theme="mode" :data-palette="palette">
    <PThemePicker v-model="palette" :mode="mode" label="主题色" :options="options" />
  </div>
</template>
```

`themeColors(palette, mode)` 返回同一来源的完整语义色，用于 Canvas 图表。切换只更新颜色，不重置筛选、草稿、图表范围或正在执行的任务，不重新播放插画。减少动态下取消颜色缓动，其他情况下仅允许变量手册规定的局部过渡。

## 偏好与降级

`usePassionTheme` 在初始化时读取 localStorage，可显式注入兼容 storage 和独立 key。返回 palette、mode 两个 ref。无记录、损坏 JSON、未知枚举、存储受限或非浏览器环境均可正常渲染，非法字段各自回到默认值。首次初始化不写入，之后变更只保存两项外观字段。组件本身不调用用户设置接口，不含身份、凭据或业务数据。

偏好作用于当前浏览器，当前未提供云端同步或跨标签页实时广播。真实站点接入时应明确访客、不同账号和公开状态站的存储策略，保留既有站点主题设置兼容边界。隔离预览无需数据库和网络。

当前后台及密钥页继续读取浏览器中的色盘偏好，不按账号切换。管理员侧栏不展示色盘选择器，只保留现有浅深模式开关；已有其他色盘偏好继续生效，没有记录时使用默认蓝绿配色。浅深模式继续以站点既有 `theme` 与 html `.dark` 为准，由 `usePassionAppearance` 传给公共组件，避免与原主题开关产生两个生效模式。独立设计预览仍提供 `PThemePicker`。此策略只保存外观，不包含身份或业务数据。

## 验收

1. 默认色盘在浅色使用主题蓝、深色使用荧光绿，四套预设在五种屏宽、浅深模式下保持布局与功能，选中项同时有勾选和文字。
2. 按 Tab 进入当前色盘，方向键选择，Space 激活，选择后不丢焦点，原生单选组名称在同一应用中互不冲突。
3. 刷新恢复外观，存储损坏和拒绝写入时仍可切换。原有筛选与图表范围在颜色切换后保留。
4. 8 种组合分别检查正文 4.5、必要图形和焦点 3 的规定对比，检查状态色没有被预设覆盖。
5. 品牌图与状态图跟随强调色，尺寸不跳变，减少动态时显示完整终态。检查离线和外部资源请求。

逐组件契约见 [PThemePicker](specs/navigation.md#pthemepicker)，当前实现边界见[差异表](implementation-gaps.md)。
