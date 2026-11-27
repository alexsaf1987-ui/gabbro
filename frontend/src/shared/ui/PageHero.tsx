export interface PageHeroProps {
  /** Бронзовый чип над заголовком — как у главной (D-024). */
  eyebrow?: string
  title: string
}

/** Компактная «каменная» полоса внутренних страниц (D-044/D-045): тот же визуальный
 *  язык, что у главной (D-024) — шум, тёмный градиент, бронзовый акцент, чип и
 *  градиентный заголовок. Высота фиксированная (не «скачет» при переходах), поэтому
 *  в полосе только чип и заголовок; подзаголовок переносится в контент (`PageLead`,
 *  D-045). Тексты передаются вызывающей страницей из модулей контента (§7), не
 *  зашиты в компонент. */
export function PageHero({ eyebrow, title }: PageHeroProps) {
  return (
    <section className="page-hero">
      <div className="container page-hero__inner">
        {eyebrow !== undefined && <p className="page-hero__eyebrow">{eyebrow}</p>}
        <h1 className="page-hero__title">{title}</h1>
      </div>
    </section>
  )
}
