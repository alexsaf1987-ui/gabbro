import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './app/App'
import { initMetrica } from './shared/lib/metrica'

// D-048: счётчик Яндекс.Метрики инициализируется до первого рендера. Работает только
// на публичных страницах (админка исключена внутри модуля); без VITE_YM_COUNTER_ID
// и в тестах — no-op.
initMetrica()

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)