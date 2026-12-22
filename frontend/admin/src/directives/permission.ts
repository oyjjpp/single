import type { App, DirectiveBinding } from 'vue'
import { useUserStore } from '@/stores/user'

function check(binding: DirectiveBinding<string | string[]>) {
  const userStore = useUserStore()
  const mode = binding.arg === 'all' ? 'all' : 'any'
  return userStore.hasPermission(binding.value, mode)
}

export function setupPermissionDirective(app: App) {
  app.directive('permission', {
    mounted(el, binding) {
      if (!check(binding)) {
        el.parentNode?.removeChild(el)
      }
    },
  })
}
