<template>
  <div class="chrome">
    <div class="chrome-view">
      <div class="chrome-page">
        <span class="cp-head"></span>
        <span v-for="n in 6" :key="n" class="cp-card"></span>
      </div>
    </div>
  </div>
</template>
