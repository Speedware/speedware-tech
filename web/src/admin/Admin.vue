<script setup>
import { useRoute, useRouter } from 'vue-router';
import { api, session } from './api.js';
import AppIcon from '../components/AppIcon.vue';
import BrandLogo from '../components/BrandLogo.vue';
import '../admin.css';

const route = useRoute();
const router = useRouter();
const sections = [
  { id: 'overview', path: '/admin', name: 'Обзор', icon: '<rect x="4" y="4" width="7" height="7" rx="1.5"/><rect x="13" y="4" width="7" height="7" rx="1.5"/><rect x="4" y="13" width="7" height="7" rx="1.5"/><rect x="13" y="13" width="7" height="7" rx="1.5"/>' },
  { id: 'messages', path: '/admin/messages', name: 'Заявки', icon: '<path d="M4 5h16v11H11l-5 4v-4H4z"/><path d="M8 9h8M8 12h5"/>' },
  { id: 'posts', path: '/admin/posts', name: 'Статьи', icon: '<path d="M14 3H6v18h12V7z"/><path d="M14 3v4h4M9 12h6M9 16h6"/>' },
  { id: 'software', path: '/admin/software', name: 'Софт', icon: '<path d="M12 4v11M7.5 11l4.5 4.5 4.5-4.5M4 20h16"/>' },
  { id: 'banner', path: '/admin/banner', name: 'Баннер', icon: '<rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 10h18"/>' },
  { id: 'settings', path: '/admin/settings', name: 'Настройки', icon: '<path d="M4 7h10M18 7h2M4 17h2M10 17h10"/><circle cx="16" cy="7" r="2"/><circle cx="8" cy="17" r="2"/>' },
];

if (!route.meta.guest) api('GET', 'me').then((me) => Object.assign(session, me), () => {});

async function logout() {
  await api('POST', 'logout').catch(() => {});
  session.login = '';
  router.push('/admin/login');
}
</script>

<template>
  <main v-if="route.meta.guest" class="admin"><RouterView /></main>
  <div v-else-if="session.login" class="admin admin-shell">
    <header class="admin-side">
      <a class="admin-brand" href="/" aria-label="Открыть сайт"><BrandLogo mark-only /><span>Админ-панель</span></a>
      <nav class="admin-nav" aria-label="Разделы админ-панели">
        <RouterLink v-for="section in sections" :key="section.id" :to="section.path" :aria-current="route.meta.section === section.id ? 'page' : undefined"><AppIcon :paths="section.icon" />{{ section.name }}<span v-if="section.id === 'messages' && session.unread" class="nav-count" :aria-label="`Новых: ${session.unread}`">{{ session.unread }}</span></RouterLink>
      </nav>
      <div class="admin-account">
        <a href="/" target="_blank">Открыть сайт ↗</a>
        <button type="button" @click="logout">Выйти</button>
      </div>
    </header>
    <main class="admin-main"><RouterView :key="route.path" /></main>
  </div>
</template>
