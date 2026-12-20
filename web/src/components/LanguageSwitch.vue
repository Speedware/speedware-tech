<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { useRoute } from 'vue-router';
import { language, languages, localize, t } from '../i18n.js';

const open = defineModel('open', { type: Boolean, default: false });
const route = useRoute();
const root = ref(null);
const button = ref(null);
const target = computed(() => (route.params.lang ? route.path.slice(route.params.lang.length + 1) || '/' : route.path));

function onPointerdown(event) {
  if (!root.value.contains(event.target)) open.value = false;
}

function onFocusout(event) {
  if (event.relatedTarget && !root.value.contains(event.relatedTarget)) open.value = false;
}

function onEscape() {
  open.value = false;
  button.value.focus();
}

onMounted(() => document.addEventListener('pointerdown', onPointerdown));
onUnmounted(() => document.removeEventListener('pointerdown', onPointerdown));
</script>

<template>
  <div ref="root" class="lang" :class="{ open }" @focusout="onFocusout" @keydown.esc="onEscape">
    <button ref="button" class="lang-button" type="button" :aria-label="`${t('nav.language')}: ${language().name}`" :aria-expanded="open" aria-controls="langMenu" @click="open = !open">{{ language().id }}</button>
    <div id="langMenu" class="lang-menu">
      <RouterLink v-for="item in languages" :key="item.id" :to="localize(target, item.id)" :class="{ active: item.id === language().id }" :aria-current="item.id === language().id ? 'true' : undefined" :lang="item.id" :hreflang="item.id" @click="open = false">{{ item.name }}<small>{{ item.id }}</small></RouterLink>
    </div>
  </div>
</template>
