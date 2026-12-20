<script setup>
defineProps({ error: { type: String, default: '' }, notice: { type: String, default: '' } });
</script>

<template>
  <p v-if="error" class="form-error" role="alert">{{ error }}</p>
  <p v-else-if="notice" class="notice" role="status">{{ notice }}</p>
</template>
