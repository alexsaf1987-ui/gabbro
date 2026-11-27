// Баннер демо-стенда (D-050 решение 5): «Тестовый демонстрационный сайт…».
// Рендерится только в демо-профиле `VITE_DEMO_PROFILE=moscow` и только на публичных
// страницах — компонент подключён в `Layout`, который админку не оборачивает.
import { DEMO_BANNER_TEXT, isMoscowDemo } from '../content/market'

export function DemoBanner() {
  if (!isMoscowDemo()) return null
  return (
    <div className="demo-banner" role="note">
      <span className="demo-banner__badge" aria-hidden="true">
        Демо
      </span>
      <span>{DEMO_BANNER_TEXT}</span>
    </div>
  )
}
