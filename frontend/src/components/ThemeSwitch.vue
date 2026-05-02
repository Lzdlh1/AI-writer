<template>
  <label class="theme-switch">
    <input type="checkbox" v-model="isDarkMode">
    <span class="slider round">
      <span class="icon sun" v-if="!isDarkMode">☀️</span>
      <span class="icon moon" v-else>🌙</span>
    </span>
  </label>
</template>

<script setup lang="ts">
import { isDarkMode } from '../composables/theme'
</script>

<style scoped>
.theme-switch {
  position: relative;
  display: inline-block;
  width: 64px;
  height: 32px;
}

.theme-switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider {
  position: absolute;
  cursor: pointer;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: var(--border-color);
  transition: .4s;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 8px;
}

.slider.round {
  border-radius: 34px;
}

.slider:before {
  position: absolute;
  content: "☀️";
  display: flex;
  justify-content: center;
  align-items: center;
  font-size: 14px;
  height: 24px;
  width: 24px;
  left: 4px;
  bottom: 4px;
  background-color: white;
  transition: .4s;
  border-radius: 50%;
  z-index: 2;
  box-shadow: 0 2px 4px rgba(0,0,0,0.2);
}

input:checked + .slider:before {
  content: "🌙";
  transform: translateX(32px);
  background-color: #2F3136;
}

input:checked + .slider {
  background-color: #4A90E2;
}

.icon {
  display: none; /* Hide the static icons behind since we put it on the thumb */
}
</style>
