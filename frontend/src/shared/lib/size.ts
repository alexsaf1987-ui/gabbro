// Разбор строки размера из DTO (`80x80x50`) на составляющие и подпись (§8).

export interface SizeMm {
  widthMm: number
  heightMm: number
  thicknessMm: number
  label: string
}

export function parseSizeMm(sizeMm: string): SizeMm | null {
  const parts = sizeMm.split('x').map((part) => Number(part.trim()))
  if (parts.length !== 3 || parts.some((value) => !Number.isFinite(value) || value <= 0)) {
    return null
  }
  const [widthMm, heightMm, thicknessMm] = parts
  return {
    widthMm,
    heightMm,
    thicknessMm,
    label: `${widthMm}×${heightMm}×${thicknessMm} мм`,
  }
}
