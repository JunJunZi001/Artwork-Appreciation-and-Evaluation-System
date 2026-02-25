import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '../stores/user'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue')
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('../views/Register.vue')
  },
  {
    path: '/dashboard',
    name: 'Dashboard',
    component: () => import('../views/Dashboard.vue'),
    meta: { requiresAuth: true },
    children: [
      {
        path: 'art-style',
        name: 'ArtStyle',
        component: () => import('../views/ArtStyle.vue')
      },
      {
        path: 'how-to-analyze',
        name: 'HowToAnalyze',
        component: () => import('../views/HowToAnalyze.vue')
      },
      {
        path: 'ai-analysis',
        name: 'AIAnalysis',
        component: () => import('../views/AIAnalysis.vue')
      },
      {
        path: 'evaluation',
        name: 'Evaluation',
        component: () => import('../views/Evaluation.vue')
      },
      {
        path: 'history',
        name: 'History',
        component: () => import('../views/HistoryView.vue')
      }
    ]
  },
  {
    path: '/',
    redirect: '/dashboard'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const userStore = useUserStore()
  const isAuthenticated = userStore.token

  // If accessing the root path, determine the redirect target based on token status
  if (to.path === '/') {
    if (isAuthenticated) {
      next('/dashboard')
    } else {
      next('/login')
    }
  } else if (to.meta.requiresAuth && !isAuthenticated) {
    next('/login')
  } else if (isAuthenticated && (to.path === '/login' || to.path === '/register')) {
    next('/dashboard')
  } else {
    next()
  }
})

export default router