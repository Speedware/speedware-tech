<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { localize, t } from '../i18n.js';
import { readableOn } from '../color.js';

const props = defineProps({ banner: { type: Object, required: true } });
const router = useRouter();
const bar = ref(null);
let observer;
const internal = computed(() => {
  const url = props.banner.linkUrl;
  return url.startsWith('/') && !['notFound', undefined].includes(router.resolve(url).name);
});
const target = computed(() => {
  const url = props.banner.linkUrl;
  return router.resolve(url).params.lang ? url : localize(url);
});

onMounted(() => {
  const site = bar.value.parentElement;
  observer = new ResizeObserver(() => site.style.setProperty('--banner-h', `${bar.value.offsetHeight}px`));
  observer.observe(bar.value);
});
onUnmounted(() => {
  observer.disconnect();
  document.querySelector('.site')?.style.removeProperty('--banner-h');
});
</script>

<template>
  <div ref="bar" class="banner" role="region" :aria-label="t('nav.banner')" :style="{ background: banner.color, color: readableOn(banner.color) }">
    <span>{{ banner.text }}</span>
    <template v-if="banner.linkUrl">
      <RouterLink v-if="internal" :to="target">{{ banner.linkText }} →</RouterLink>
      <a v-else :href="banner.linkUrl">{{ banner.linkText }} →</a>
    </template>
  </div>
</template>
