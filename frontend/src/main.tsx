import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import '@picocss/pico/css/pico.blue.min.css'
import { App } from './App'
import { filesApi } from './infrastructure/filesApi'
import './styles.css'

const root = document.getElementById('root')
if (!root) throw new Error('Missing application root')

createRoot(root).render(
  <StrictMode>
    <App api={filesApi} />
  </StrictMode>,
)
