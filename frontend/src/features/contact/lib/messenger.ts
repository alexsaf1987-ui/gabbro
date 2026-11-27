// Мессенджеры публичной страницы: контракт настроек — массив {type,url}
// (DATABASE.md §2.10, API.md §5.9/§6.22/§6.23; D-055). Подпись выводится из типа.

const KNOWN_MESSENGER_LABELS: Record<string, string> = {
  telegram: 'Telegram',
  whatsapp: 'WhatsApp',
  viber: 'Viber',
  instagram: 'Instagram',
}

/** Человекочитаемая подпись мессенджера по типу из настроек; неизвестный — с заглавной буквы. */
export function messengerLabel(type: string): string {
  const normalized = type.trim().toLowerCase()
  if (normalized === '') return ''
  return KNOWN_MESSENGER_LABELS[normalized] ?? normalized.charAt(0).toUpperCase() + normalized.slice(1)
}
