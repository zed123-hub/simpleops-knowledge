// 右键菜单（全局只有一个，组件 shared/ui/ContextMenu.vue 负责显示）。

import { reactive } from 'vue'

export interface MenuItem {
  label: string
  icon?: string
  action?: () => void
  children?: MenuItem[] // 有子菜单时鼠标悬停展开
  danger?: boolean
  disabled?: boolean
  separator?: boolean // 在这一项前面画一条分隔线
}

export const menuState = reactive({ visible: false, x: 0, y: 0, items: [] as MenuItem[] })

/** 在鼠标位置显示菜单 */
export function showContextMenu(event: MouseEvent, items: MenuItem[]) {
  event.preventDefault()
  event.stopPropagation()
  menuState.items = items
  // 靠近窗口右边或底部时往回挪，避免菜单被裁掉。
  menuState.x = Math.min(event.clientX, window.innerWidth - 240)
  menuState.y = Math.min(event.clientY, window.innerHeight - 40 * items.length - 16)
  menuState.visible = true
}

export function hideContextMenu() {
  menuState.visible = false
}
