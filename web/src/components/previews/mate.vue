<script setup>
import { t } from '../../i18n.js';
</script>

<template>
  <div class="project-preview">
    <div class="mate">
      <div class="watch">
        <div class="watch-case">
          <div class="watch-screen">
            <div class="watch-top"><span class="watch-rec">{{ t('preview.recording') }}</span><span>10:09</span></div>
            <div class="mate-wave"><span v-for="n in 9" :key="n"></span></div>
            <span class="mate-stop"></span>
          </div>
        </div>
      </div>
      <div class="mate-notes">
        <div class="mate-note">
          <span class="mate-kind">{{ t('preview.reminder') }}</span>
          <b>{{ t('preview.reminderText') }}</b>
          <span class="mate-when">{{ t('preview.reminderWhen') }}</span>
        </div>
        <div class="mate-note">
          <span class="mate-kind mate-kind-event">{{ t('preview.event') }}</span>
          <b>{{ t('preview.eventText') }}</b>
          <span class="mate-when">{{ t('preview.eventWhen') }}</span>
        </div>
        <div class="mate-note">
          <span class="mate-kind mate-kind-note">{{ t('preview.note') }}</span>
          <b>{{ t('preview.noteText') }}</b>
        </div>
      </div>
    </div>
  </div>
</template>
