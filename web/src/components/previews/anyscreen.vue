<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { t } from '../../i18n.js';
import { pad, useInterval } from '../../timers.js';

const digits = ['9', '5', '5', '8', '9', '6'];
const start = 9 * 60 + 56;
const seconds = ref(start);
const lit = ref(-1);
const timeLeft = computed(() => `${pad(Math.floor(seconds.value / 60))}:${pad(seconds.value % 60)}`);
let timer;

function step(index) {
  lit.value = index;
  const all = index === digits.length;
  timer = setTimeout(() => {
    lit.value = -1;
    timer = setTimeout(() => step(all ? 0 : index + 1), all ? 320 : 220);
  }, all ? 700 : 500);
}

onMounted(() => step(0));
onUnmounted(() => clearTimeout(timer));
useInterval(() => { seconds.value = seconds.value > 0 ? seconds.value - 1 : start; }, 1000);
</script>

<template>
  <div class="project-preview">
    <div class="tv">
      <div class="tv-frame">
        <div class="tv-screen">
          <div class="pairing-box">
            <div class="pairing-brand">Any<span>screen</span></div>
            <p>{{ t('preview.pairing') }}</p>
            <div class="code-boxes">
              <div v-for="(digit, i) in digits" :key="i" class="code-digit" :class="{ lit: lit === i || lit === digits.length }"><span class="code-digit-value">{{ digit }}</span></div>
            </div>
            <p class="pairing-expiry">{{ t('preview.expires') }} <span>{{ timeLeft }}</span></p>
          </div>
        </div>
      </div>
      <div class="tv-stand"></div>
    </div>
  </div>
</template>
