import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue';
import { onBeforeRouteLeave } from 'vue-router';
import { api } from './api.js';

const rules = new Intl.PluralRules('ru');

export function plural(count, one, few, many) {
  return `${count} ${{ one, few }[rules.select(count)] ?? many}`;
}

export function matches(query, ...values) {
  const text = values.join(' ').toLowerCase();
  return query.toLowerCase().split(/\s+/).every((word) => text.includes(word));
}

export function translationState(state) {
  if (!state) return { value: '…', text: '' };
  if (!state.enabled) return { value: 'Не подключён', text: 'Везде русский текст' };
  if (state.error) return { value: 'Ошибка', text: state.error };
  if (state.ready < state.total) return { value: 'Идёт', text: `${state.ready} из ${state.total} фрагментов` };
  return { value: 'Готов', text: 'Всё переведено' };
}

export function useTranslation() {
  const state = ref(null);
  let timer;
  let closed = false;

  async function refresh() {
    const result = await api('GET', 'translation').catch(() => null);
    if (!result || closed) return;
    state.value = result;
    if (result.enabled && !result.error && result.ready < result.total) timer = setTimeout(refresh, 3000);
  }

  onMounted(refresh);
  onUnmounted(() => {
    closed = true;
    clearTimeout(timer);
  });
  return state;
}

export function useStatus() {
  const error = ref('');
  const notice = ref('');
  const busy = ref(false);

  async function run(action, done = '') {
    error.value = '';
    notice.value = '';
    busy.value = true;
    try {
      const result = await action();
      notice.value = done;
      return result;
    } catch (cause) {
      error.value = cause.message;
      window.scrollTo({ top: 0 });
      return undefined;
    } finally {
      busy.value = false;
    }
  }

  return { error, notice, busy, run };
}

export function useUnsaved(source) {
  const dirty = ref(false);
  let muted = true;
  watch(source, () => { if (!muted) dirty.value = true; }, { deep: true });

  async function reset() {
    muted = true;
    await nextTick();
    dirty.value = false;
    muted = false;
  }

  const warn = (event) => { if (dirty.value) event.preventDefault(); };
  onMounted(() => window.addEventListener('beforeunload', warn));
  onUnmounted(() => window.removeEventListener('beforeunload', warn));
  onBeforeRouteLeave((to) => !dirty.value || to.meta.guest || confirm('Изменения не сохранены. Уйти со страницы?'));
  return { dirty, reset };
}
