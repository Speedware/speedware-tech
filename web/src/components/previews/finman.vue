<script setup>
import { ref } from 'vue';
import { t } from '../../i18n.js';
import { useInterval } from '../../timers.js';

const values = ['128400', '131900', '126750', '134200'];
const index = ref(0);
useInterval(() => { index.value = (index.value + 1) % values.length; }, 2600);
</script>

<template>
  <div class="project-preview">
    <div class="finman-card">
      <div class="finman-header">
        <span class="finman-logo">Finman</span>
        <span class="finman-badge">{{ t('preview.balance') }}</span>
      </div>
      <div class="finman-balance">
        <span class="finman-digits" aria-hidden="true">
          <template v-for="(digit, i) in values[index]" :key="i">
            <span v-if="i === 3" class="finman-sep"></span>
            <span class="finman-digit-slot"><span class="finman-digit-strip" :style="{ transform: `translateY(-${digit * 1.15}em)` }"><span v-for="n in 10" :key="n">{{ n - 1 }}</span></span></span>
          </template>
        </span>
        <span class="finman-currency">₽</span>
      </div>
      <div class="finman-stats">
        <div class="finman-stat finman-stat-income">
          <span class="finman-stat-label">{{ t('preview.income') }}</span>
          <span class="finman-stat-value">+34 459</span>
        </div>
        <div class="finman-stat finman-stat-expense">
          <span class="finman-stat-label">{{ t('preview.expenses') }}</span>
          <span class="finman-stat-value">−16 757</span>
        </div>
      </div>
      <svg class="finman-chart" viewBox="0 0 240 100" preserveAspectRatio="none" aria-hidden="true">
        <defs>
          <linearGradient id="finmanFill" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#12a866" stop-opacity="0.22" />
            <stop offset="100%" stop-color="#12a866" stop-opacity="0" />
          </linearGradient>
        </defs>
        <path d="M0,80 L30,65 L60,72 L90,50 L120,55 L150,30 L180,38 L210,15 L240,20 L240,100 L0,100 Z" fill="url(#finmanFill)" />
        <path d="M0,80 L30,65 L60,72 L90,50 L120,55 L150,30 L180,38 L210,15 L240,20" fill="none" stroke="#12a866" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" vector-effect="non-scaling-stroke" />
      </svg>
    </div>
  </div>
</template>
