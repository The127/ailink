import { createRouter, createWebHistory } from 'vue-router'

// The shell reads the room from the address, so the routes render nothing themselves.
const nothing = { render: () => null }

// The router reads the address when it is made, so make it after the login has
// put the address back.
export const appRouter = () =>
  createRouter({
    history: createWebHistory(),
    routes: [
      { path: '/', component: nothing },
      { path: '/rooms/:roomId([0-9a-f-]{36})', component: nothing },
      { path: '/settings', component: nothing },
      { path: '/:rest(.*)*', redirect: '/' },
    ],
  })
