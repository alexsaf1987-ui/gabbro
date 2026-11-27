import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { PageLead } from './PageLead'

describe('PageLead (D-045): подзаголовок — первый абзац контента', () => {
  it('рендерит текст обычным абзацем контента вне полосы .page-hero', () => {
    const { container } = render(<PageLead>Цены указаны за 1 м² с НДС.</PageLead>)

    expect(screen.getByText('Цены указаны за 1 м² с НДС.')).toHaveClass('page-lead')
    expect(container.querySelector('p.page-lead')).not.toBeNull()
    expect(container.querySelector('.page-hero')).toBeNull()
  })
})
