<script setup>
import { t } from '../../i18n.js';
</script>

<template>
  <div class="project-preview">
    <div class="fenestra">
      <div class="kiosk">
        <div class="kiosk-frame">
          <div class="kiosk-screen">
            <div class="kiosk-page">
              <span class="kp-hero"></span>
              <span class="kp-line"></span>
              <span class="kp-line kp-line-short"></span>
              <div class="kp-grid"><span v-for="n in 4" :key="n"></span></div>
            </div>
            <div class="kiosk-splash">
              <img src="/image/projects/previews/fenestra.svg" alt="" />
              <span class="kiosk-progress"></span>
            </div>
          </div>
        </div>
        <span class="kiosk-stem"></span>
        <span class="kiosk-base"></span>
      </div>
      <div class="fen-card">
        <div class="fen-head"><span>{{ t('preview.kiosk') }}</span><span class="fen-status">Up</span></div>
        <div class="fen-beats"><span v-for="n in 20" :key="n"></span></div>
        <dl class="fen-rows">
          <div><dt>{{ t('preview.screen') }}</dt><dd>{{ t('preview.portrait') }}</dd></div>
          <div><dt>{{ t('preview.refresh') }}</dt><dd>{{ t('preview.refreshValue') }}</dd></div>
          <div><dt>Heartbeat</dt><dd>{{ t('preview.heartbeatValue') }}</dd></div>
        </dl>
      </div>
    </div>
  </div>
</template>
