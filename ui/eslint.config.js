import pluginVue from 'eslint-plugin-vue'
import globals from 'globals'
import tseslint from 'typescript-eslint'
import { designTokens, stylesheetParser } from './lint/designTokens.js'

const features = ['agents', 'home', 'rooms', 'settings', 'thread']

// Only design/ uses the library behind the controls, so that they look and work the same.
const onlyInDesign = { group: ['reka-ui', 'reka-ui/**'], message: 'use a component from design/' }

// A folder may use design/ and api/. Features don't use each other, and only
// app/ puts them together, through each folder's index.
const isolated = (folder, forbidden) => ({
  files: [`src/${folder}/**/*.{ts,vue}`],
  rules: {
    'no-restricted-imports': ['error', { patterns: [
      ...forbidden.map((other) => ({ group: [`**/${other}`, `**/${other}/**`], message: `${folder}/ must not depend on ${other}/` })),
      ...(folder === 'design' ? [] : [onlyInDesign]),
    ] }],
  },
})

export default tseslint.config(
  { ignores: ['dist/**', 'coverage/**', 'src/api/generated/**'] },
  ...tseslint.configs.recommended,
  ...pluginVue.configs['flat/essential'],
  { languageOptions: { globals: globals.browser, parserOptions: { parser: tseslint.parser } } },
  ...features.map((feature) => isolated(feature, ['app', 'api/generated', ...features.filter((other) => other !== feature)])),
  isolated('design', ['app', 'api', ...features]),
  isolated('api', ['app', 'design', ...features]),
  {
    files: ['src/**/*.{vue,css}'],
    ignores: ['src/design/tokens.css'],
    plugins: { design: designTokens },
    rules: { 'design/design-tokens': 'error' },
  },
  { files: ['src/**/*.css'], languageOptions: { parser: stylesheetParser } },
  // The index leaves out withApi, so that the app doesn't ship what only tests use.
  {
    files: ['src/app/**/*.{ts,vue}'],
    rules: {
      'no-restricted-imports': ['error', { patterns: [{ regex: `\\.\\./(?!api/withApi$)(${[...features, 'api', 'design'].join('|')})/.+(?<!\\.css)$`, message: "import from the folder's index" }, onlyInDesign] }],
    },
  },
)
