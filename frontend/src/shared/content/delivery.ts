// Контент страницы «Доставка» (§13–14, D-041, Этап 20). Тексты — данные, не JSX (принцип §7):
// страница информационная (без карты/калькулятора и без состава заказа) — расчёт доставки
// выполняется только при оформлении заказа (checkout).
// Демо-профиль «Москва» (D-050): география переводится рыночным модулем; BY-текст — дефолт.

import { marketDeep } from './market'

export interface DeliveryFeature {
  id: string
  title: string
  text: string
}

export interface DeliveryTransport {
  id: string
  label: string
  text: string
}

export interface DeliveryContent {
  eyebrow: string
  title: string
  lead: string
  features: DeliveryFeature[]
  transportTitle: string
  transportNote: string
  transports: DeliveryTransport[]
  contactsTitle: string
  contactsText: string
  catalogCta: string
  checkoutCta: string
}

export const deliveryContent: DeliveryContent = marketDeep({
  eyebrow: 'Доставка по Беларуси',
  title: 'Доставка',
  lead:
    'Наша доставка собственным транспортом охватывает всю Беларусь: возим плитку из габбро-диабаза со склада в Борисове до вашего адреса по дорогам республики.',
  features: [
    {
      id: 'transport',
      title: 'Собственный транспорт',
      text: 'Доставляем заказы своим транспортом — от одной паллеты до 20 тонн. Для каждого заказа подбираем машину подходящего класса, поэтому плитка приезжает целой и в срок.',
    },
    {
      id: 'cost',
      title: 'От чего зависит стоимость',
      text: 'Стоимость перевозки зависит от объёма и веса заказа, класса транспорта и расстояния от склада в Борисове до точки доставки. Чем больше плитки и дальше маршрут — тем выше стоимость.',
    },
    {
      id: 'server',
      title: 'Как рассчитывается доставка',
      text: 'Точную стоимость рассчитывает сервер при оформлении заказа: укажите адрес или точку на карте — маршрут от склада и цена приходят с сервера. Клиент не рассчитывает стоимость сам.',
    },
    {
      id: 'pickup',
      title: 'Самовывоз со склада',
      text: 'Можно забрать плитку самостоятельно со склада в Борисове — без оплаты доставки. Адрес склада и график работы уточняйте по телефону.',
    },
  ],
  transportTitle: 'Классы транспорта',
  transportNote: 'Стоимость перевозки = база + километры × ставка. Подходящий класс машины зависит от общей массы заказа.',
  transports: [
    { id: '1_5t', label: 'До 1,5 т', text: 'Небольшие заказы' },
    { id: '5t', label: 'До 5 т', text: 'Средние партии' },
    { id: '20t', label: 'До 20 т', text: 'Крупные объёмы' },
  ],
  contactsTitle: 'Контакты',
  contactsText: 'Уточните условия, сроки и удобное время доставки по телефону или email.',
  catalogCta: 'Перейти в каталог',
  checkoutCta: 'Оформить заказ',
})
