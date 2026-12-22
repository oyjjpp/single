const viewModules = import.meta.glob('/src/views/**/*.vue')

export function resolveView(componentPath: string) {
  const key = `/src/views/${componentPath}.vue`
  const loader = viewModules[key]
  if (!loader) {
    throw new Error(`未找到页面组件：${componentPath}`)
  }
  return loader
}
