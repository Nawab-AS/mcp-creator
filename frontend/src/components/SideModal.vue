<script setup lang="ts">
import { ref, watch } from 'vue'

const props = withDefaults(defineProps<{
  open: boolean,
  busy?: boolean,
  beforeClose: (canceled: boolean, forceOpen: () => void) => Promise<void> | void,
  // beforeClose(<cancelled>) --> <force to stay open>?
}>(), {
  busy: false,
})

const FLASH_DURATION = 400
const BACKDROP_CLOSE_DELAY = 500

const flash = ref<{
  forcedOpen: boolean,
  active: boolean,
  timeout: ReturnType<typeof setTimeout> | undefined
}>({
  forcedOpen: false,
  active: false,
  timeout: undefined,
})

const openedAt = ref(props.open ? Date.now() : 0)

watch(() => props.open, (open) => {
  if (open) {
    openedAt.value = Date.now()
    return
  }

  clearTimeout(flash.value.timeout)
  flash.value.active = false
})

function closeFromBackdrop() {
  if (Date.now() - openedAt.value < BACKDROP_CLOSE_DELAY) return
  void close(true)
}

async function close(cancelled: boolean = false) {
  if (props.busy) return

  flash.value.forcedOpen = false
  await props.beforeClose(cancelled, () => { flash.value.forcedOpen = true })
  if (!flash.value.forcedOpen) return
  
  clearTimeout(flash.value.timeout)
  flash.value.active = true
  flash.value.timeout = setTimeout(() => {
    flash.value.active = false
  }, FLASH_DURATION)

}
</script>

<template>
    <Teleport to="#modals">
        <Transition name="fade">
            <div v-if="props.open" id="modal-bg" @click.self="closeFromBackdrop"></div>
        </Transition>
        <Transition name="slide" appear>
            <div v-if="props.open" id="side-modal" @click.stop :class="{ flash: flash.active }">
              <div id="slot">
                <slot>No slot content</slot>
              </div>
              <span id="modal-actions">
                <button @click.stop="close()" class="save" :disabled="props.busy">{{ props.busy ? 'Saving…' : 'Save' }}</button>
                <button @click.stop="close(true)" class="cancel" :disabled="props.busy">Cancel</button>
              </span>
            </div>
        </Transition>
    </Teleport>
</template>

<style scoped>
#modal-bg {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    background-color: rgba(0, 0, 0, 0.58);
    z-index: 1000;
}

#slot {
  flex: 1 1 auto;
  min-height: 0;
  width: 100%;

  overflow-y: auto;
  overflow-x: hidden;
}

#side-modal {
    position: fixed;
    top: 0;
    right: 0;
    width: 25rem;
    height: 100%;
    background-color: var(--surface);
    color: var(--text-primary);
    padding: 1.25rem;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    border: 1px solid var(--border);
    border-radius: var(--radius-surface) 0 0 var(--radius-surface);
    z-index: 1001;
}

#side-modal.flash {
  animation: warning-flash v-bind(FLASH_DURATION + 'ms') ease-in-out;
}

@keyframes warning-flash {
  /**** flash ****/
  0%, 100% {
    background-color: var(--surface);
    border-color: transparent;
    transform: translateX(0);
  }
  45%, 65% {
    background-color: var(--danger);
    border-color: #d14343;
  }

  /**** shake ****/
  15%, 45%, 75% {
    transform: translateX(-6px);
  }
  30%, 60%, 90% {
    transform: translateX(6px);
  }
}


#modal-actions {
  flex: 0 0 auto;
  position: sticky;
  bottom: 0;
  margin-top: 1rem;
  display: flex;
  gap: 0.5rem;
}

#modal-actions button {
  padding: 0.375rem 0.625rem;
  font-size: 0.8rem;
  font-weight: 600;
  border: 1px solid transparent;
  border-radius: var(--radius-control);
	cursor: pointer;
  transition: background-color 0.2s ease, border-color 0.2s ease;
}

#modal-actions button:disabled {
  cursor: wait;
  opacity: 0.7;
}

#side-modal button.save {
  background-color: var(--accent-deep);
  border-color: var(--accent);
	color: white;
}

#side-modal button.cancel {
  background-color: #3c3c3c;
  border-color: var(--border-strong);
  color: var(--text-primary);
}


.fade-enter-active, .fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter-from, .fade-leave-to {
  opacity: 0;
}


.slide-enter-active {
  transition: all 0.2s ease-out;
  transition-delay: 0.1s;
}

.slide-enter-from {
  transform: translateX(100%);
}


.slide-leave-active {
  transition: all 0.2s ease-in;
}

.slide-leave-to {
  transform: translateX(100%);
}
</style>