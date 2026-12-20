import { onMounted, onUnmounted } from 'vue';

export function useInterval(callback, delay) {
  let timer;
  onMounted(() => { timer = setInterval(callback, delay); });
  onUnmounted(() => clearInterval(timer));
}

export const pad = (value) => String(value).padStart(2, '0');
