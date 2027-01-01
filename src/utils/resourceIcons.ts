import {
  IconBolt,
  IconBuildings,
  IconForms,
  IconListCheck,
  IconMailOpened,
  IconRadar,
  IconRobot,
  IconRss,
  IconTemplate,
  IconUser,
  IconUsersGroup,
  IconWebhook,
} from '@tabler/icons-react'

// The icon of each kind of resource, the same wherever the navigation or a menu shows it. A Broadcast's is its Channel's (channelIcons).
export const resourceIcons = {
  automation: IconRobot,
  broadcastSeries: IconRss,
  capturedMessage: IconMailOpened,
  contact: IconUser,
  dataSource: IconRadar,
  onsiteForm: IconForms,
  rule: IconBolt,
  segment: IconUsersGroup,
  signupItem: IconListCheck,
  template: IconTemplate,
  webhook: IconWebhook,
  workspace: IconBuildings,
}
