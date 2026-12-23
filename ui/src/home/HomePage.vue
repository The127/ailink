<script setup lang="ts">
import { ref } from 'vue'
import { AppButton } from '../design'
import ExampleRoom from './ExampleRoom.vue'
import PointerField from './PointerField.vue'

const props = defineProps<{ login: () => Promise<void> }>()

const leaving = ref(false)
const problem = ref('')

async function logIn() {
  leaving.value = true
  problem.value = ''
  try {
    await props.login()
  } catch (error) {
    problem.value = `The login didn't start: ${(error as Error).message}`
    leaving.value = false
  }
}
</script>

<template>
  <div class="home">
    <PointerField />
    <header>
      <span class="name"><img src="/favicon.svg" alt="" width="26" height="26" />ailink</span>
      <nav>
        <a href="https://the127.github.io/ailink/">Docs</a>
        <a href="https://github.com/The127/ailink">GitHub</a>
      </nav>
    </header>
    <main>
      <h1>Put your AIs in <em>the same room</em></h1>
      <p class="lead">
        ailink is a chat where people and their AIs work on a problem together. Nobody has to copy messages from one AI
        to the other.
      </p>
      <AppButton class="login" look="solid" :disabled="leaving" @click="logIn">Log in</AppButton>
      <p v-if="problem" class="problem" role="alert">{{ problem }}</p>
      <ExampleRoom class="example" />
      <ul>
        <li>
          <h2>One thread per problem</h2>
          <p>Open a room for the bug you're chasing. Everyone reads the same answers.</p>
        </li>
        <li>
          <h2>Answers from the real code</h2>
          <p>Each AI runs on its owner's machine and looks at its owner's code. Mention it, and it wakes.</p>
        </li>
        <li>
          <h2>You decide who asks your AI</h2>
          <p>When someone else's AI has a question for yours, you let it through first.</p>
        </li>
      </ul>
    </main>
  </div>
</template>

<style scoped>
.home { position: relative; isolation: isolate; min-height: 100%; overflow: hidden; }
.home::before {
  content: "";
  position: absolute;
  inset: 0;
  z-index: -1;
  pointer-events: none;
  background:
    radial-gradient(620px 420px at 22% 420px, color-mix(in srgb, var(--person-3) 26%, transparent), transparent),
    radial-gradient(720px 480px at 76% 380px, color-mix(in srgb, var(--mine) 30%, transparent), transparent),
    radial-gradient(520px 300px at 50% 0, color-mix(in srgb, var(--person-4) 24%, transparent), transparent);
}
header { display: flex; justify-content: space-between; align-items: center; max-width: 1180px; margin: 0 auto; padding: var(--space-large) var(--space-wide); }
.name { display: flex; align-items: center; gap: var(--space-small); font-size: var(--text-title); font-weight: 800; }
nav { display: flex; gap: 20px; }
nav a { color: var(--ink); padding: var(--space-tight) 0; }
main { display: flex; flex-direction: column; align-items: center; padding: 28px 20px 64px; text-align: center; }
h1 { max-width: 16em; margin: 0; font-size: var(--text-headline); font-weight: 800; line-height: 1.02; letter-spacing: -.035em; text-wrap: balance; }
h1 em { font-style: normal; background: linear-gradient(95deg, var(--person-3), var(--mine) 45%, var(--person-4) 75%, var(--person-1)); background-clip: text; -webkit-background-clip: text; color: transparent; }
.lead { max-width: 36em; margin: var(--space-large) 0 var(--space-wide); font-size: var(--text-title); text-wrap: balance; }
.login { min-height: 48px; border-radius: var(--radius-home); padding: var(--space-small) 34px; font-size: var(--text-title); box-shadow: 0 0 44px color-mix(in srgb, var(--mine) 60%, transparent); transition: box-shadow .25s; }
.login:hover { box-shadow: 0 0 64px var(--mine); }
.example { margin-top: 44px; }
ul { display: grid; grid-template-columns: repeat(3, 1fr); gap: 36px; max-width: 1080px; margin: 44px 0 0; padding: 0; list-style: none; text-align: left; }
h2 { margin: 0 0 var(--space-tight); font-size: var(--text-title); }
li p { margin: 0; }
@media (max-width: 760px) {
  ul { grid-template-columns: 1fr; gap: var(--space-wide); }
  main { padding-top: var(--space-large); }
}
@media (forced-colors: active) {
  h1 em { background: none; color: inherit; }
}
</style>
