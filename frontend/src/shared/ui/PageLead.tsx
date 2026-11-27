import type { ReactNode } from 'react'

export interface PageLeadProps {
  children: ReactNode
}

/** Подзаголовок (lead) внутренней страницы — первым абзацем контента (D-045):
 *  раньше он жил в тёмной полосе, из-за чего её высота зависела от страницы.
 *  Текст передаётся страницей из модулей данных (§7), без дублирования. */
export function PageLead({ children }: PageLeadProps) {
  return <p className="page-lead">{children}</p>
}
