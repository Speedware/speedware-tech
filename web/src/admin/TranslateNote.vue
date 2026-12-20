<script setup>
import { session } from './api.js';
</script>

<template>
  <p class="translate-note">
    <template v-if="session.translation">Пишите на русском. На остальные языки сайт переведёт сам.</template>
    <template v-else>Перевод не подключён, на всех языках будет русский текст. <RouterLink to="/admin/settings">Подробнее</RouterLink></template>
  </p>
</template>
