// Контент главной страницы (§7). Тексты/ссылки/изображения — данные, не JSX:
// их можно менять без изменения бизнес-логики. Изображения — пояснительные
// seed-иллюстрации (§44), заменяются реальными фото перед production.
// Демо-профиль «Москва» (D-050): география переводится рыночным модулем; BY-текст — дефолт.

import { marketDeep, marketValue } from './market'
import { demoCatalogImage } from './productImages'

export interface Advantage {
  id: string
  title: string
  description: string
}

export interface PropertyRow {
  id: string
  label: string
  value: string
}

export interface GalleryItem {
  id: string
  src: string
  alt: string
}

export interface CallToAction {
  id: string
  label: string
  to: string
  variant: 'primary' | 'secondary'
}

export interface HomeContent {
  hero: {
    eyebrow: string
    title: string
    subtitle: string
  }
  advantagesTitle: string
  advantages: Advantage[]
  propertiesTitle: string
  propertiesNote: string
  properties: PropertyRow[]
  galleryTitle: string
  gallery: GalleryItem[]
  cta: CallToAction[]
}

export const homeContent: HomeContent = marketDeep({
  hero: {
    eyebrow: 'Натуральный камень · Борисов',
    title: 'Плитка из габбро-диабаза',
    subtitle:
      'Прочный, морозостойкий и долговечный камень глубокого чёрного цвета. Расчёт площади, количества и веса — прямо в каталоге.',
  },
  advantagesTitle: 'Почему габбро-диабаз',
  advantages: [
    {
      id: 'strength',
      title: 'Высокая прочность',
      description: 'Плотная структура камня выдерживает нагрузки на мощение, лестницы и фасады.',
    },
    {
      id: 'water',
      title: 'Водопоглощение до 0,1 %',
      description: 'Камень почти не впитывает влагу — устойчив к загрязнениям и перепадам температур.',
    },
    {
      id: 'frost',
      title: 'Морозостойкость',
      description: 'Многократные циклы замораживания и оттаивания не разрушают поверхность.',
    },
    {
      id: 'durability',
      title: 'Срок службы более 300 лет',
      description: 'Природный камень сохраняет форму и цвет на протяжении поколений.',
    },
    {
      id: 'aesthetics',
      title: 'Глубокий чёрный цвет',
      description: 'Однородная тёмная текстура с мягким блеском подходит для современных проектов.',
    },
  ],
  propertiesTitle: 'Физико-механические свойства',
  propertiesNote: 'Значения приведены справочно и не влияют на расчёт стоимости.',
  properties: [
    { id: 'density', label: 'Плотность', value: '2 900–3 100 кг/м³' },
    { id: 'compression', label: 'Прочность на сжатие', value: 'высокая' },
    { id: 'water', label: 'Водопоглощение', value: 'до 0,1 %' },
    { id: 'frost', label: 'Морозостойкость', value: 'высокая' },
    { id: 'lifetime', label: 'Долговечность', value: 'более 300 лет' },
  ],
  galleryTitle: 'Текстура и применение',
  gallery: [
    { id: 'setts', src: marketValue('/images/gabbro-setts.jpg', demoCatalogImage), alt: 'Фактура колотой брусчатки из габбро-диабаза' },
    { id: 'tiles', src: marketValue('/images/gabbro-tiles.jpg', demoCatalogImage), alt: 'Плитка из габбро-диабаза на объекте' },
    { id: 'paving', src: marketValue('/images/gabbro-paving.jpg', demoCatalogImage), alt: 'Мощение брусчаткой из габбро-диабаза' },
  ],
  cta: [
    { id: 'catalog', label: 'Перейти в каталог', to: '/catalog', variant: 'primary' },
    { id: 'contact', label: 'Связаться с продавцом', to: '#contact', variant: 'secondary' },
  ],
})
