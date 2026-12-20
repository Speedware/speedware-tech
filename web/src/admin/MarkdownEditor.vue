<script setup>
import { onUnmounted, ref, watch } from 'vue';
import { api } from './api.js';

const body = defineModel({ type: String, required: true });
const emit = defineEmits(['error']);
const area = ref(null);
const imageInput = ref(null);
const html = ref('');
const previewing = ref(false);
const dragging = ref(false);
let timer;
let request = 0;

async function refresh() {
  const current = ++request;
  try {
    const result = await api('POST', 'preview', { body: body.value });
    if (current === request) html.value = result.html;
  } catch (cause) {
    if (current === request) emit('error', cause.message);
  }
}

function insert(text, selectFrom, selectTo) {
  const start = area.value.selectionStart;
  area.value.focus();
  if (!document.execCommand('insertText', false, text)) {
    area.value.setRangeText(text, start, area.value.selectionEnd, 'end');
    area.value.dispatchEvent(new Event('input'));
  }
  if (selectFrom !== undefined) area.value.setSelectionRange(start + selectFrom, start + selectTo);
}

const selected = () => area.value.value.slice(area.value.selectionStart, area.value.selectionEnd);

function wrap(mark) {
  const text = selected();
  insert(mark + text + mark, mark.length, mark.length + text.length);
}

function prefix(mark) {
  insert((selected() || ' ').split('\n').map((row) => mark + row.trim()).join('\n'));
}

function link() {
  const text = selected() || 'текст';
  insert(`[${text}](https://)`, 1, 1 + text.length);
}

function codeBlock() {
  const text = selected();
  insert(`\n\`\`\`\n${text}\n\`\`\`\n`, 5, 5 + text.length);
}

async function uploadImage(file) {
  const form = new FormData();
  form.append('image', file);
  try {
    const { url } = await api('POST', 'images', form);
    emit('error', '');
    const alt = file.name.replace(/\.[^.]+$/, '').replace(/[[\]]/g, '');
    const before = area.value.value.slice(0, area.value.selectionStart);
    const lead = !before || before.endsWith('\n\n') ? '' : before.endsWith('\n') ? '\n' : '\n\n';
    insert(`${lead}![${alt}](${url})\n`, lead.length + 2, lead.length + 2 + alt.length);
  } catch (cause) {
    emit('error', cause.message);
  }
}

function onPick() {
  if (imageInput.value.files[0]) uploadImage(imageInput.value.files[0]);
  imageInput.value.value = '';
}

function onPaste(event) {
  const file = Array.from(event.clipboardData.files).find((item) => item.type.startsWith('image/'));
  if (!file) return;
  event.preventDefault();
  uploadImage(file);
}

function onDragOver(event) {
  if (!event.dataTransfer.types.includes('Files')) return;
  event.preventDefault();
  dragging.value = true;
}

function onDrop(event) {
  dragging.value = false;
  if (!event.dataTransfer.files.length) return;
  event.preventDefault();
  uploadImage(event.dataTransfer.files[0]);
}

watch(body, () => {
  clearTimeout(timer);
  timer = setTimeout(refresh, 350);
}, { immediate: true });
onUnmounted(() => clearTimeout(timer));
</script>

<template>
  <div class="editor" :class="{ previewing, dragging }">
    <div class="editor-bar">
      <button type="button" title="Жирный" @click="wrap('**')"><b>Ж</b></button>
      <button type="button" title="Курсив" @click="wrap('*')"><i>К</i></button>
      <button type="button" title="Заголовок" @click="prefix('## ')">H2</button>
      <button type="button" title="Список" @click="prefix('- ')">Список</button>
      <button type="button" title="Ссылка" @click="link">Ссылка</button>
      <button type="button" title="Код в строке" @click="wrap('`')">Код</button>
      <button type="button" title="Блок кода" @click="codeBlock">Блок кода</button>
      <button type="button" title="Картинка" @click="imageInput.click()">Картинка</button>
      <input ref="imageInput" type="file" accept="image/png,image/jpeg,image/webp,image/gif" hidden @change="onPick" />
      <button type="button" class="editor-toggle" :aria-pressed="previewing" @click="previewing = !previewing">Просмотр</button>
    </div>
    <div class="editor-body">
      <textarea ref="area" v-model="body" aria-label="Текст статьи в Markdown" spellcheck="true" placeholder="Текст статьи в Markdown. Картинку можно перетащить или вставить из буфера." @paste="onPaste" @dragover="onDragOver" @dragleave="dragging = false" @drop="onDrop"></textarea>
      <div class="editor-preview prose" v-html="html"></div>
    </div>
  </div>
</template>
