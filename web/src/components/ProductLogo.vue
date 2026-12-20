<script setup>
defineProps({ product: { type: Object, required: true } });
</script>

<template>
  <span class="product-logo" :class="product.tile && `tile-${product.tile}`"><img :src="product.logo" :style="{ scale: product.scale }" alt="" /></span>
</template>
