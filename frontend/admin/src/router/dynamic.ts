import type { RouteRecordRaw, Router } from 'vue-router'
import Layout from '@/layouts/index.vue'
import type { MenuItem } from '@/types/api'
import { resolveView } from '@/router/views'

const addedRouteNames = new Set<string>()

function collectPageRoutes(menus: MenuItem[], routes: RouteRecordRaw[]) {
  for (const menu of menus) {
    if (menu.type === 1 && menu.children?.length) {
      collectPageRoutes(menu.children, routes)
      continue
    }
    if (menu.type !== 2 || !menu.component || menu.external) {
      continue
    }
    const routeName = menu.routeName || `menu-${menu.id}`
    routes.push({
      path: menu.path.replace(/^\//, ''),
      name: routeName,
      component: resolveView(menu.component),
      meta: {
        title: menu.name,
        permission: menu.permission,
        keepAlive: menu.keepAlive,
      },
    })
  }
}

export function addMenuRoutes(router: Router, menus: MenuItem[]) {
  const children: RouteRecordRaw[] = []
  collectPageRoutes(menus, children)

  const root: RouteRecordRaw = {
    path: '/',
    name: 'RootLayout',
    component: Layout,
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '工作台' },
      },
      {
        path: 'profile',
        name: 'Profile',
        component: () => import('@/views/profile/index.vue'),
        meta: { title: '个人设置' },
      },
      ...children,
    ],
  }

  if (router.hasRoute('RootLayout')) {
    router.removeRoute('RootLayout')
  }
  router.addRoute(root)
  addedRouteNames.add('RootLayout')

  if (!router.hasRoute('NotFound')) {
    router.addRoute({
      path: '/:pathMatch(.*)*',
      name: 'NotFound',
      component: () => import('@/views/error/404.vue'),
    })
  }
}

export function resetDynamicRoutes(router: Router) {
  if (router.hasRoute('RootLayout')) {
    router.removeRoute('RootLayout')
  }
  if (router.hasRoute('NotFound')) {
    router.removeRoute('NotFound')
  }
  addedRouteNames.clear()
}
