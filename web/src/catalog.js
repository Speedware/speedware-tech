const github = 'https://github.com/Speedware';
const logos = import.meta.glob('./logos/*.svg', { eager: true, query: '?url', import: 'default' });

const fenestraInstall = `git clone https://github.com/Speedware/fenestra-webkiosk.git
cd fenestra-webkiosk
cp config/includes.chroot/etc/kiosk/kiosk.conf.default.example config/includes.chroot/etc/kiosk/kiosk.conf.default
./build-docker.sh`;

export const products = [
  { id: 'finman', group: 'personal', scale: 1.04, url: `${github}/finman` },
  { id: 'nextgate', group: 'personal', scale: 1.05, url: 'https://nextgate.pro', badge: 'partner', tile: 'black' },
  { id: 'mobility', group: 'personal', scale: 1.25, url: `${github}/mobility-tracker`, badge: 'restart', tile: 'dark' },
  { id: 'mate', group: 'personal', scale: 1.2, badge: 'soon' },
  { id: 'swid', group: 'personal', scale: 0.7, badge: 'soon', tile: 'ink' },
  { id: 'anyscreen', group: 'b2b', scale: 0.94, url: `${github}/anyscreen`, player: `${github}/anyscreen/releases/latest/download/app-release.apk`, platform: 'Linux · Android TV · Web', install: 'curl -fsSL https://raw.githubusercontent.com/Speedware/anyscreen/main/deploy.sh | sudo bash' },
  { id: 'tandem', group: 'b2b', url: `${github}/tandem`, platform: 'Windows 10/11 · x64', download: `${github}/tandem/releases/latest/download/Tandem-Setup.exe` },
  { id: 'fenestra', group: 'b2b', scale: 0.74, url: `${github}/fenestra-webkiosk`, tile: 'orange', platform: 'Live USB OS · x86-64', install: fenestraInstall },
  { id: 'calsync', group: 'utils', scale: 1.08, url: `${github}/calsync` },
  { id: 'scrlog', group: 'utils', scale: 1.16, url: `${github}/scrlog`, platform: 'Windows 10/11', download: `${github}/scrlog/releases/latest` },
].map((product) => ({ ...product, logo: logos[`./logos/${product.id}.svg`] }));

const pick = (...ids) => ids.map((id) => products.find((product) => product.id === id));

export const featured = pick('finman', 'nextgate', 'anyscreen', 'mate');

export const ownApps = pick('anyscreen', 'scrlog', 'tandem', 'fenestra');

export const productPath = (product) => (product.install ? `/products/${product.id}` : `/products#${product.id}`);

export const productGroups = ['personal', 'b2b', 'utils'].map((id) => ({
  id,
  items: products.filter((product) => product.group === id),
}));

export const categoryIcons = {
  folder: ['Папка', '<path d="M3 6h6l2 3h10v10H3z"/>'],
  office: ['Документ', '<path d="M14 3H6v18h12V7z"/><path d="M14 3v4h4M9 12h6M9 16h6"/>'],
  design: ['Карандаш', '<path d="M4 20l4-1L19 8l-3-3L5 16z"/><path d="M14 7l3 3"/>'],
  engineering: ['Куб', '<path d="M12 3l8 4.5v9L12 21l-8-4.5v-9z"/><path d="M4 7.5l8 4.5 8-4.5M12 12v9"/>'],
  development: ['Код', '<path d="M8 7l-5 5 5 5M16 7l5 5-5 5M14 4l-4 16"/>'],
  shield: ['Щит', '<path d="M12 3l7 3v5c0 5-3 8.5-7 10-4-1.5-7-5-7-10V6z"/><path d="M9 12l2 2 4-4"/>'],
  globe: ['Глобус', '<circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c3 3 3 15 0 18M12 3c-3 3-3 15 0 18"/>'],
  media: ['Видео', '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M10 9l5 3-5 3z"/>'],
  music: ['Музыка', '<circle cx="7" cy="18" r="2.5"/><circle cx="17" cy="16" r="2.5"/><path d="M9.5 18V6l10-2v12"/>'],
  games: ['Игры', '<rect x="3" y="7" width="18" height="11" rx="5"/><path d="M8 10.5v4M6 12.5h4M15.5 11.5h.01M17.5 14h.01"/>'],
  tools: ['Инструменты', '<path d="M14 6a4 4 0 0 1 5-1l-2.5 2.5 2 2L21 7a4 4 0 0 1-5 5l-8 8-3-3 8-8a4 4 0 0 1 1-3z"/>'],
  database: ['База данных', '<ellipse cx="12" cy="6" rx="7" ry="3"/><path d="M5 6v12c0 1.7 3 3 7 3s7-1.3 7-3V6M5 12c0 1.7 3 3 7 3s7-1.3 7-3"/>'],
  education: ['Учёба', '<path d="M12 5l10 4.5L12 14 2 9.5z"/><path d="M6 12v4c2 2.5 10 2.5 12 0v-4"/>'],
  chat: ['Общение', '<path d="M4 5h16v11H11l-5 4v-4H4z"/><path d="M8 9h8M8 12h5"/>'],
  system: ['Система', '<rect x="5" y="5" width="14" height="14" rx="2"/><rect x="9.5" y="9.5" width="5" height="5"/><path d="M9 2v3M15 2v3M9 19v3M15 19v3M2 9h3M2 15h3M19 9h3M19 15h3"/>'],
  phone: ['Телефон', '<rect x="7" y="3" width="10" height="18" rx="2"/><path d="M11 18h2"/>'],
};

export const categoryIcon = (id) => (categoryIcons[id] ?? categoryIcons.folder)[1];

export const softwareProducts = [{ id: 'fenestra', short: 'Fenestra ISO', name: 'Fenestra: ISO на странице продукта' }];

export const services = [
  { id: 'development', path: '/services#development', icon: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 9h18M8 13l2 2-2 2M13 17h3"/>' },
  { id: 'printing', path: '/services#printing', icon: '<path d="M4 4h16M12 4v4M10 8h4l-2 3z"/><path d="M7 14h10M6 17h12M5 20h14"/>' },
];

export const contactEmail = 'hub@speedware.tech';
