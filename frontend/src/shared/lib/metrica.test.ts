// TASK-250 / D-048: счётчик Метрики — публичные страницы, SPA-hit, админка вне аналитики.
// Модуль читает окружение лениво (при каждом вызове), поэтому `vi.stubEnv` + `resetModules`
// дают полный контроль над ID и режимом; внешний скрипт не загружается — сеть не нужна.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const ID = '112825339'

async function loadMetrica() {
  vi.resetModules()
  return await import('./metrica')
}

/** Очередь вызовов `ym` — тот же механизм, что в официальном сниппете до загрузки tag.js. */
function ymCalls(): unknown[][] {
  const queue = window.ym as { a?: unknown[][] } | undefined
  return queue?.a ?? []
}

function injectedScripts(): HTMLScriptElement[] {
  return Array.from(document.head.querySelectorAll<HTMLScriptElement>('script[src*="mc.yandex.ru"]'))
}

beforeEach(() => {
  vi.stubEnv('VITE_YM_COUNTER_ID', ID)
  vi.stubEnv('MODE', 'production')
  injectedScripts().forEach((script) => script.remove())
  delete window.ym
})

afterEach(() => {
  vi.unstubAllEnvs()
})

describe('isAdminPath', () => {
  it('админка и её вложенные маршруты — true', async () => {
    const { isAdminPath } = await loadMetrica()
    expect(isAdminPath('/admin')).toBe(true)
    expect(isAdminPath('/admin/orders')).toBe(true)
    expect(isAdminPath('/admin/settings')).toBe(true)
  })

  it('публичные маршруты — false (в т.ч. похожие по началу строки)', async () => {
    const { isAdminPath } = await loadMetrica()
    expect(isAdminPath('/')).toBe(false)
    expect(isAdminPath('/catalog')).toBe(false)
    expect(isAdminPath('/administrator')).toBe(false)
  })
})

describe('isMetricaEnabled', () => {
  it('ID задан, режим не тестовый, путь публичный → true', async () => {
    const { isMetricaEnabled } = await loadMetrica()
    expect(isMetricaEnabled('/catalog')).toBe(true)
  })

  it('пустой ID → false (аналитика выключена)', async () => {
    vi.stubEnv('VITE_YM_COUNTER_ID', '')
    const { isMetricaEnabled } = await loadMetrica()
    expect(isMetricaEnabled('/')).toBe(false)
  })

  it('тестовый режим → false', async () => {
    vi.stubEnv('MODE', 'test')
    const { isMetricaEnabled } = await loadMetrica()
    expect(isMetricaEnabled('/')).toBe(false)
  })

  it('админка → false даже с заданным ID', async () => {
    const { isMetricaEnabled } = await loadMetrica()
    expect(isMetricaEnabled('/admin')).toBe(false)
  })
})

describe('initMetrica', () => {
  it('загружает tag.js с ID счётчика и шлёт init с webvisor:true', async () => {
    const { initMetrica } = await loadMetrica()
    initMetrica('/')

    const scripts = injectedScripts()
    expect(scripts).toHaveLength(1)
    expect(scripts[0].src).toBe(`https://mc.yandex.ru/metrika/tag.js?id=${ID}`)
    expect(scripts[0].async).toBe(true)

    const [call] = ymCalls()
    expect(call?.[0]).toBe(ID)
    expect(call?.[1]).toBe('init')
    expect(call?.[2]).toMatchObject({ webvisor: true, clickmap: true, trackLinks: true })
  })

  it('повторный вызов не дублирует скрипт', async () => {
    const { initMetrica } = await loadMetrica()
    initMetrica('/')
    initMetrica('/')
    expect(injectedScripts()).toHaveLength(1)
  })

  it('без ID и на /admin ничего не загружается и ym не создаётся', async () => {
    const withoutId = await loadMetrica()
    vi.stubEnv('VITE_YM_COUNTER_ID', '')
    withoutId.initMetrica('/')
    expect(injectedScripts()).toHaveLength(0)
    expect(window.ym).toBeUndefined()

    vi.stubEnv('VITE_YM_COUNTER_ID', ID)
    const onAdmin = await loadMetrica()
    onAdmin.initMetrica('/admin')
    expect(injectedScripts()).toHaveLength(0)
    expect(window.ym).toBeUndefined()
  })

  it('в тестовом режиме (без stub) счётчик не инициализируется', async () => {
    vi.stubEnv('MODE', 'test')
    const { initMetrica } = await loadMetrica()
    initMetrica('/')
    expect(injectedScripts()).toHaveLength(0)
  })
})

describe('trackPageView (SPA)', () => {
  it('переход на другую страницу отправляет hit с новым URL и title', async () => {
    const { initMetrica, trackPageView } = await loadMetrica()
    initMetrica('/')
    trackPageView('/catalog')

    const calls = ymCalls()
    expect(calls).toHaveLength(2)
    expect(calls[1]?.[0]).toBe(ID)
    expect(calls[1]?.[1]).toBe('hit')
    expect(calls[1]?.[2]).toBe('http://localhost:3000/catalog')
    expect(calls[1]?.[3]).toMatchObject({ title: document.title })
  })

  it('повторный hit по тому же URL не отправляется (StrictMode/эффекты)', async () => {
    const { initMetrica, trackPageView } = await loadMetrica()
    initMetrica('/')
    trackPageView('/catalog')
    trackPageView('/catalog')
    expect(ymCalls()).toHaveLength(2)
  })

  it('просмотр админки не отправляется', async () => {
    const { initMetrica, trackPageView } = await loadMetrica()
    initMetrica('/')
    trackPageView('/admin/orders')
    expect(ymCalls()).toHaveLength(1)
  })

  it('при выключенной аналитике hit не отправляется', async () => {
    vi.stubEnv('VITE_YM_COUNTER_ID', '')
    const { initMetrica, trackPageView } = await loadMetrica()
    initMetrica('/')
    trackPageView('/catalog')
    expect(window.ym).toBeUndefined()
  })
})
