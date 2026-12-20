import { reactive } from 'vue';
import router from '../router.js';

export const session = reactive({ login: '', maxUploadMb: 0, translation: false, unread: 0 });

function expired() {
  const { fullPath, meta } = router.currentRoute.value;
  session.login = '';
  if (!meta.guest) router.replace({ path: '/admin/login', query: { next: fullPath } });
}

export async function api(method, path, body) {
  const form = body instanceof FormData;
  let response;
  try {
    response = await fetch(`/api/admin/${path}`, {
      method,
      headers: body && !form ? { 'Content-Type': 'application/json' } : {},
      body: body && !form ? JSON.stringify(body) : body,
    });
  } catch {
    throw new Error('Нет связи с сервером. Проверьте соединение.');
  }
  const result = await response.json().catch(() => ({}));
  if (response.ok) return result;
  if (response.status === 401) expired();
  throw new Error(result.error || `Сервер ответил ошибкой ${response.status}`);
}

export function upload(method, path, body, onProgress) {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest();
    xhr.open(method, `/api/admin/${path}`);
    xhr.responseType = 'json';
    xhr.upload.addEventListener('progress', (event) => event.lengthComputable && onProgress(event.loaded / event.total));
    xhr.addEventListener('load', () => {
      if (xhr.status === 200) return resolve(xhr.response);
      if (xhr.status === 401) expired();
      return reject(new Error(xhr.response?.error || `Сервер ответил ошибкой ${xhr.status}`));
    });
    xhr.addEventListener('error', () => reject(new Error('Загрузка прервалась. Проверьте соединение и повторите.')));
    xhr.send(body);
  });
}
