<script setup>
defineProps({ filters: { type: Array, required: true }, label: { type: String, required: true } });
const query = defineModel('query', { type: String, required: true });
const filter = defineModel('filter', { type: String, required: true });
</script>

<template>
  <div class="list-tools">
    <input v-model="query" class="list-search" type="search" name="search" :aria-label="label" :placeholder="label" />
    <div class="segments" role="group" aria-label="Фильтр">
      <button v-for="item in filters" :key="item.id" type="button" :aria-pressed="filter === item.id" @click="filter = item.id">{{ item.name }} <span>{{ item.count }}</span></button>
    </div>
  </div>
</template>
