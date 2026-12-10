import { createRouter, createWebHistory } from 'vue-router'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'today', component: () => import('./views/TodayView.vue') },
    { path: '/session', name: 'session', component: () => import('./views/SessionView.vue') },
    { path: '/metronome', name: 'metronome', component: () => import('./views/MetronomeView.vue') },
    { path: '/plan/:week?', name: 'plan', component: () => import('./views/PlanView.vue') },
    { path: '/songs', name: 'songs', component: () => import('./views/SongsView.vue') },
    { path: '/review', name: 'review', component: () => import('./views/ReviewView.vue') },
    { path: '/history', name: 'history', component: () => import('./views/HistoryView.vue') },
    { path: '/library/:tab?', name: 'library', component: () => import('./views/LibraryView.vue') },
    { path: '/more', name: 'more', component: () => import('./views/MoreView.vue') },
    { path: '/settings', name: 'settings', component: () => import('./views/SettingsView.vue') },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
  scrollBehavior: () => ({ top: 0 }),
})
