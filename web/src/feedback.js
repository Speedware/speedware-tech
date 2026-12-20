import { reactive } from 'vue';

export const feedback = reactive({ open: false, topic: '' });

export function openFeedback(topic = '') {
  Object.assign(feedback, { open: true, topic });
}

export async function sendFeedback(message) {
  const response = await fetch('/api/messages', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(message),
  }).catch(() => null);
  if (response?.ok) return 'sent';
  return response?.status === 429 ? 'tooMany' : 'failed';
}
