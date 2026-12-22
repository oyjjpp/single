import { createRouter, createWebHistory } from 'vue-router'
import { getAccessToken } from '@/api/http'
import { addMenuRoutes } from '@/router/dynamic'
import { useUserStore } from '@/stores/user'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/login/index.vue'),
      meta: { public: true },
    },
  ],
})

router.beforeEach(async (to) => {
  const userStore = useUserStore()
  const loggedIn = Boolean(getAccessToken())

  if (to.meta.public) {
    if (loggedIn && to.path === '/login') {
      return '/dashboard'
    }
    return true
  }

  if (!loggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  if (!userStore.routesReady) {
    try {
      await userStore.bootstrap()
      addMenuRoutes(router, userStore.menus)
      return { ...to, replace: true }
    } catch {
      userStore.reset()
      return '/login'
    }
  }

  return true
})

export default router
