import { t } from './i18n.js';

export function addCopyButton(pre) {
  const button = document.createElement('button');
  button.type = 'button';
  button.className = 'copy-btn';
  button.textContent = t('post.copy');
  button.addEventListener('click', async () => {
    try {
      await navigator.clipboard.writeText(pre.querySelector('code').textContent.trimEnd());
      button.textContent = t('post.copied');
    } catch {
      button.textContent = t('post.copyFailed');
    }
    setTimeout(() => { button.textContent = t('post.copy'); }, 1800);
  });
  pre.append(button);
}
