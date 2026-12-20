import { shallowRef } from 'vue';

export const languages = [
  { id: 'ru', name: 'Русский' },
  { id: 'en', name: 'English' },
  { id: 'de', name: 'Deutsch' },
  { id: 'it', name: 'Italiano' },
];

const files = import.meta.glob('../../locales/*.json', { import: 'default' });
const current = shallowRef({ language: languages[0], messages: {} });

export async function loadLocale(id) {
  const messages = await files[`../../locales/${id}.json`]();
  return { language: languages.find((item) => item.id === id), messages };
}

export function setLocale(locale) {
  current.value = locale;
  document.documentElement.lang = locale.language.id;
}

export const language = () => current.value.language;

export function t(key, params = {}) {
  const value = key.split('.').reduce((node, part) => node?.[part], current.value.messages) ?? key;
  if (typeof value !== 'string') return value;
  return value.replace(/\{(\w+)\}/g, (match, name) => params[name] ?? match);
}

export function localize(target, id = language().id) {
  if (id === languages[0].id) return target;
  return `/${id}${target.replace(/^\/(?=#|$)/, '')}`;
}

export function formatDate(value) {
  const date = new Date(value);
  return t('date.pattern', { day: date.getDate(), month: t('date.months')[date.getMonth()], year: date.getFullYear() });
}

export function formatSize(bytes) {
  const units = t('units');
  const power = Math.min(Math.floor(Math.log2(Math.max(bytes, 1)) / 10), units.length - 1);
  const size = bytes / 1024 ** power;
  const value = String(Number(size.toFixed(power > 0 && size < 10 ? 1 : 0)));
  return `${language().id === 'en' ? value : value.replace('.', ',')} ${units[power]}`;
}
