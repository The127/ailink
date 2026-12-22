import { createRouter, createWebHistory } from 'vue-router'

// The shell reads the room from the address, so the routes render nothing themselves.
const nothing = { render: () => null }

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: nothing },
    { path: '/rooms/:roomId(\\d+)', component: nothing },
    { path: '/:rest(.*)*', redirect: '/' },
  ],
})
