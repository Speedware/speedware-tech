<script setup>
import { computed, ref } from 'vue';
import { t } from '../i18n.js';
import { api, session } from './api.js';
import { matches, useStatus } from './form.js';
import FormStatus from './FormStatus.vue';
import ListTools from './ListTools.vue';

const { error, busy, run } = useStatus();
const messages = ref(null);
const query = ref('');
const filter = ref('all');

async function load() {
  messages.value = await api('GET', 'messages');
  session.unread = messages.value.filter((message) => !message.seen).length;
}

run(load);

const groups = { all: () => true, fresh: (message) => !message.seen, seen: (message) => message.seen };
const names = { all: 'Все', fresh: 'Новые', seen: 'Прочитанные' };
const filters = computed(() => Object.keys(groups).map((id) => ({ id, name: names[id], count: messages.value.filter(groups[id]).length })));
const found = computed(() => messages.value.filter((message) => groups[filter.value](message) && matches(query.value, message.name, message.contact, message.text)));

const topics = { '': 'Общий вопрос', development: t('services.development.name'), printing: t('services.printing.name'), anyscreen: 'Anyscreen', fenestra: 'Fenestra' };
const date = (value) => new Date(value).toLocaleString('ru', { day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit' });

function link(contact) {
  if (/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(contact)) return `mailto:${contact}`;
  if (/^@\w{4,}$/.test(contact)) return `https://t.me/${contact.slice(1)}`;
  if (/^\+?[\d\s()-]{7,}$/.test(contact)) return `tel:${contact.replace(/[^\d+]/g, '')}`;
  return undefined;
}

const mark = (message) => run(async () => {
  await api('PUT', `messages/${message.id}`, { seen: !message.seen });
  await load();
});

const remove = (message) => confirm('Удалить заявку?') && run(async () => {
  await api('DELETE', `messages/${message.id}`);
  await load();
});
</script>

<template>
  <div class="admin-title"><h1>Заявки</h1></div>
  <FormStatus :error="error" />
  <template v-if="messages?.length">
    <ListTools v-model:query="query" v-model:filter="filter" :filters="filters" label="Поиск по заявкам" />
    <ul v-if="found.length" class="rows">
      <li v-for="message in found" :key="message.id" class="message">
        <div class="message-head">
          <b>{{ message.name || 'Без имени' }}</b>
          <component :is="link(message.contact) ? 'a' : 'span'" class="message-contact" :href="link(message.contact)" target="_blank" rel="noopener">{{ message.contact }}</component>
          <span v-if="!message.seen" class="badge badge-partner">Новая</span>
          <span class="row-info">{{ topics[message.topic] }} · {{ date(message.createdAt) }}</span>
        </div>
        <p>{{ message.text }}</p>
        <div class="admin-actions">
          <button class="link-button" type="button" :disabled="busy" @click="mark(message)">{{ message.seen ? 'Вернуть в новые' : 'Прочитано' }}</button>
          <button class="link-button link-danger" type="button" :disabled="busy" @click="remove(message)">Удалить</button>
        </div>
      </li>
    </ul>
    <p v-else class="empty">Ничего не нашлось</p>
  </template>
  <p v-else-if="messages" class="empty">Заявок пока нет. Сюда приходят сообщения из формы на сайте.</p>
</template>
