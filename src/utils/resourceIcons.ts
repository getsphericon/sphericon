import {
  IconBolt,
  IconBuildings,
  IconForms,
  IconListCheck,
  IconMailOpened,
  IconRadar,
  IconRobot,
  IconSend,
  IconTemplate,
  IconUser,
  IconUsersGroup,
  IconWebhook,
} from '@tabler/icons-react'

// The icon of each kind of resource, the same in the navigation and after a resource's name
// (PageHeader's `kind`). A Broadcast's is its Channel's (channelIcons).
export const resourceIcons = {
  automation: IconRobot,
  capturedMessage: IconMailOpened,
  contact: IconUser,
  dataSource: IconRadar,
  onsiteForm: IconForms,
  rule: IconBolt,
  sendingProvider: IconSend,
  segment: IconUsersGroup,
  signupItem: IconListCheck,
  template: IconTemplate,
  webhook: IconWebhook,
  workspace: IconBuildings,
}
