import { createMemoryHistory, createRouter } from 'vue-router'

// routerAt gives a component in a test a router that is at the address already.
export async function routerAt(address: string) {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/:any(.*)*', component: { render: () => null } }] })
  await router.push(address)
  return router
}
