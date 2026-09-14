<template>
  <label class="theme-switch">
    <input type="checkbox" v-model="isDarkMode" aria-label="切换深浅色主题">
    <span class="slider"></span>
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
  cursor: pointer;
  -webkit-tap-highlight-color: transparent;
  transition: transform var(--t-press);
}
.theme-switch:active { transform: scale(0.96); }

.theme-switch input {
  opacity: 0;
  width: 0;
  height: 0;
}

.slider {
  position: absolute;
  inset: 0;
  background-color: var(--bg-overlay-l3);
  border: 1px solid var(--border-neutral-l2);
  border-radius: 34px;
  transition: background-color var(--transition-base), border-color var(--transition-base);
}

/* 滑块：用线性 SVG 图标替代 emoji，颜色随当前主题确定 */
.slider:before {
  position: absolute;
  content: "";
  display: block;
  height: 24px;
  width: 24px;
  left: 3px;
  top: 3px;
  border-radius: 50%;
  background-color: #ffffff;
  background-image: url("data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='%231a1b1d' stroke-width='2.2' stroke-linecap='round'><circle cx='12' cy='12' r='4'/><line x1='12' y1='2' x2='12' y2='5'/><line x1='12' y1='19' x2='12' y2='22'/><line x1='2' y1='12' x2='5' y2='12'/><line x1='19' y1='12' x2='22' y2='12'/><line x1='4.6' y1='4.6' x2='6.7' y2='6.7'/><line x1='17.3' y1='17.3' x2='19.4' y2='19.4'/><line x1='4.6' y1='19.4' x2='6.7' y2='17.3'/><line x1='17.3' y1='6.7' x2='19.4' y2='4.6'/></svg>");
  background-repeat: no-repeat;
  background-position: center;
  background-size: 13px 13px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.18);
  transition: transform var(--transition-base), background-color var(--transition-base);
  z-index: 2;
}

input:checked + .slider:before {
  transform: translateX(32px);
  background-color: #2f3136;
  background-image: url("data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' width='24' height='24' viewBox='0 0 24 24' fill='none' stroke='%23d1d3db' stroke-width='2.2' stroke-linecap='round'><path d='M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z'/></svg>");
}

input:checked + .slider {
  background-color: var(--bg-brand-popup);
  border-color: var(--border-brand);
}

/* 按下时滑块轻微回缩，强化点击痕迹 */
.theme-switch:active .slider:before { transform: scale(0.88); }
.theme-switch:active input:checked + .slider:before { transform: translateX(32px) scale(0.88); }
</style>
