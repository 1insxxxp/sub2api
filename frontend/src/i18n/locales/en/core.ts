import { mergeMessages } from '../mergeMessages'
import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import batchImage from './batchImage'
import misc from './misc'
import restored from './restored'
import lottery from './lottery'
import manager from './manager'
import modelStatus from './modelStatus'
import userSupport from './userSupport'
import onsiteSupport from './onsiteSupport'
import modelProbes from './modelProbes'
import categoryDefaults from './categoryDefaults'
import qqModelMonitor from './qqModelMonitor'

const { admin: _admin, ...publicFallback } = restored

export default mergeMessages({
  admin: {
    users: {
      today: 'Today',
      total: 'Last 30d',
      platformBreakdown: 'Per-platform breakdown',
      platformOther: 'Other',
    },
  },
  adminAccessKeys,
  userSupport,
  onsiteSupport,
  modelProbes,
  qqModelMonitor,
  categoryDefaults,
  mcp,
  ...landing,
  ...common,
  ...dashboard,
  ...channelMonitorV2,
  ...batchImage,
  ...misc,
  ...lottery,
  ...manager,
  ...modelStatus,
}, publicFallback)
