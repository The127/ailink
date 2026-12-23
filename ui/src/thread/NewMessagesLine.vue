<template>
  <p data-new-messages>New messages start here</p>
</template>

<style scoped>
p { display: flex; align-items: center; gap: var(--space-medium); margin: 0; padding: var(--space-tight) var(--space-wide); color: var(--mine); font-size: var(--text-small); font-weight: 700; }
p::before, p::after { flex: 1; border-top: 2px solid; content: ""; }
@media (max-width: 800px) {
  p { padding: var(--space-tight) var(--space-large); }
}
</style>
