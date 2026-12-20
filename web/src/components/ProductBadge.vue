<script setup>
import { t } from '../i18n.js';

defineProps({ kind: { type: String, required: true } });
</script>

<template>
  <span class="badge" :class="`badge-${kind}`">{{ t(`badges.${kind}`) }}</span>
</template>
