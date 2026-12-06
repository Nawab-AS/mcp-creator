<!-- /components/Selector.vue -->
<script setup lang="ts">
import { computed } from 'vue'


// consts (TODO: move to props)
const leftIndent = 1.25;
const barWidth = 6.25;
const colors = {
  bar: {
    selected: '#2185ff',
    unselected: '#242424',
  },
  text: {
    selected: '#fff',
    selectedBg: '#161616',
    unselected: '#fff',
  }
}


// Define props matching modelValue (default for v-model) and options
const props = defineProps<{
  modelValue: string
  options: string[],
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
}>()



const indicatorStyle = computed(() => ({
  transform: `translateX(${Math.max(0, props.options.indexOf(props.modelValue)) * barWidth}rem)`,
}))

function onClick(option: string) {
  emit('update:modelValue', option)
}

</script>

<template>
  <div class="selector-buttons">
    <p 
      v-for="option in options" 
      :key="option"
      :class="{ active: modelValue === option }"
      @click="onClick(option)"
    >
      {{ option }}
  </p>
    <div class="selector-indicator" :style="indicatorStyle" aria-hidden="true"></div>
  </div>
</template>

<style scoped>

.selector-buttons {
  position: relative;
  background-color: v-bind('colors.bar.unselected');
  width: 100%;
  display: flex;
  padding-left: v-bind('leftIndent + "rem"');
  border-bottom: 2px solid v-bind('colors.bar.unselected');
}

.selector-indicator {
  position: absolute;
  left: v-bind('leftIndent + "rem"');
  bottom: -2px;
  width: v-bind('barWidth + "rem"');
  height: 2px;
  background-color: v-bind('colors.bar.selected');
  transition: transform 0.18s ease;
  pointer-events: none;
}

.active {
  color: v-bind('colors.text.selected');
  background-color: v-bind('colors.text.selectedBg');
}

p {
  flex: 0 0 v-bind('barWidth + "rem"');
  padding: 0.5rem 1rem;
  margin: 0;
  cursor: pointer;
  color: v-bind('colors.text.unselected');
  width: v-bind('barWidth + "rem"');
  text-align: center;
}

</style>
