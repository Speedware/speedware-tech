<script setup>
import BrandLogo from './BrandLogo.vue';

defineProps({ src: { type: String, default: '' } });
</script>

<template>
  <span class="post-cover"><img v-if="src" :src="src" alt="" /><BrandLogo v-else mark-only /></span>
</template>
