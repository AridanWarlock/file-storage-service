import js from '@eslint/js'
import { defineConfig } from 'eslint/config'
import reactHooks from 'eslint-plugin-react-hooks'
import tseslint from 'typescript-eslint'

export default defineConfig({
  files: ['**/*.{ts,tsx}'],
  extends: [js.configs.recommended, tseslint.configs.recommendedTypeChecked, reactHooks.configs.flat.recommended],
  languageOptions: {
    parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname },
  },
  rules: {
    'max-nested-callbacks': ['error', 4],
    'no-nested-ternary': 'error',
    'no-restricted-globals': ['error', { name: 'window', message: 'Use globalThis for browser globals.' }],
    'no-restricted-syntax': [
      'error',
      { selector: 'TemplateLiteral TemplateLiteral', message: 'Extract the nested template literal.' },
      { selector: 'JSXAttribute[name.name="role"][value.value="region"]', message: 'Use a named section.' },
      { selector: 'JSXAttribute[name.name="role"][value.value="status"]', message: 'Use an output element.' },
      {
        selector: 'JSXOpeningElement[name.name=/^(article|div|section|span)$/] > JSXAttribute[name.name="tabIndex"]',
        message: 'Keep tabIndex on interactive controls.',
      },
    ],
    '@typescript-eslint/no-non-null-assertion': 'error',
  },
})
