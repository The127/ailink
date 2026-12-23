<template>
  <p data-new-messages>New messages start here</p>
</template>

<style scoped>
p { display: flex; align-items: center; gap: 12px; margin: 0; padding: 5px 24px; color: var(--mine); font-size: var(--text-small); font-weight: 700; }
p::before, p::after { flex: 1; border-top: 2px solid; content: ""; }
@media (max-width: 800px) {
  p { padding: 5px 16px; }
}
</style>
