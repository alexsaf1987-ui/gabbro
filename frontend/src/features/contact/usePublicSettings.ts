// Общий хук публичных настроек сайта (GET /api/settings/public, §5.9).
// Используется шапкой, подвалом и контактным блоком главной: при недоступности API
// возвращает null — потребители применяют seed-fallback (D-005, TASK-141/143).

import { useEffect, useState } from 'react'
import { fetchPublicSettings } from './api'
import type { PublicSettings } from './types'

export function usePublicSettings(): PublicSettings | null {
  const [settings, setSettings] = useState<PublicSettings | null>(null)

  useEffect(() => {
    const controller = new AbortController()
    fetchPublicSettings(controller.signal)
      .then(setSettings)
      .catch(() => {
        // Fallback на seed-контакты (D-005): сайт не ломается без API/settings.
      })
    return () => controller.abort()
  }, [])

  return settings
}
