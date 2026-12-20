<script setup>
import { computed, reactive, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { t } from '../i18n.js';
import { feedback, sendFeedback } from '../feedback.js';

const empty = { name: '', contact: '', text: '', website: '' };
const route = useRoute();
const dialog = ref(null);
const form = reactive({ ...empty });
const state = ref('');
const topic = computed(() => {
  if (!feedback.topic) return '';
  const group = ['development', 'printing'].includes(feedback.topic) ? 'services' : 'products';
  return t(`${group}.${feedback.topic}.name`);
});

watch(() => feedback.open, (open) => {
  if (open) {
    state.value = '';
    dialog.value.showModal();
  } else {
    dialog.value.close();
  }
}, { flush: 'post' });
watch(() => route.path, () => { feedback.open = false; });

async function submit() {
  if (state.value === 'busy') return;
  state.value = 'busy';
  state.value = await sendFeedback({ ...form, topic: feedback.topic });
  if (state.value === 'sent') Object.assign(form, empty);
}
</script>

<template>
  <dialog ref="dialog" class="feedback" aria-labelledby="feedback-title" @close="feedback.open = false" @pointerdown.self="feedback.open = false">
    <div class="feedback-body">
      <div class="feedback-head">
        <div>
          <span v-if="topic" class="eyebrow">{{ topic }}</span>
          <h2 id="feedback-title">{{ t('feedback.title') }}</h2>
        </div>
        <button class="feedback-close" type="button" :aria-label="t('feedback.close')" @click="feedback.open = false">×</button>
      </div>
      <div v-if="state === 'sent'" class="feedback-done" role="status">
        <p>{{ t('feedback.sent') }}</p>
        <button class="btn btn-primary" type="button" @click="feedback.open = false">{{ t('feedback.close') }}</button>
      </div>
      <form v-else @submit.prevent="submit">
        <label class="field"><span>{{ t('feedback.name') }}</span><input v-model="form.name" name="name" autocomplete="name" maxlength="100" /></label>
        <label class="field"><span>{{ t('feedback.contact') }} *</span><input v-model.trim="form.contact" name="contact" minlength="4" maxlength="200" required /></label>
        <label class="field"><span>{{ t('feedback.text') }} *</span><textarea v-model="form.text" name="text" rows="5" maxlength="4000" required></textarea></label>
        <label class="feedback-trap" aria-hidden="true">Website<input v-model="form.website" name="website" tabindex="-1" autocomplete="off" /></label>
        <p v-if="['failed', 'tooMany'].includes(state)" class="form-error" role="alert">{{ t(`feedback.${state}`) }}</p>
        <button class="btn btn-primary" type="submit" :disabled="state === 'busy'">{{ t('feedback.send') }}</button>
      </form>
    </div>
  </dialog>
</template>
