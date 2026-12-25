<script setup lang="ts">
import { Events } from "@wailsio/runtime"
import { onBeforeUnmount } from "vue"
import type { SyncedSettings, ProgressUpdate } from "../pages/SyncedSettings.ts"

const syncedSettings = defineModel<SyncedSettings>('syncedSettings', { required: true })
let updates = syncedSettings.value.updates // shorthand pointer access

// list of timeouts to remove completed/errored updates after a delay
const removalTimers = new Map<string, ReturnType<typeof setTimeout>>()

function scheduleRemoval(update: ProgressUpdate) {
    const existingTimer = removalTimers.get(update.uuid)
    if (existingTimer) {
        clearTimeout(existingTimer)
        removalTimers.delete(update.uuid)
    }
    if (!update.isComplete && !update.isError) return

    const timer = setTimeout(() => {
        updates.delete(update.uuid)
        removalTimers.delete(update.uuid)
    }, update.isComplete ? 2000 : 4000)
    removalTimers.set(update.uuid, timer)
}


// event listener for progress updates from backend
const unsubscribe = Events.On("progress-update", event => {
    const update = (Array.isArray(event.data) ? event.data[0] : event.data) as ProgressUpdate
    update.progress = Math.min(Math.max(update.progress, 0), 1) // clamp progress to [0, 1]
    updates.set(update.uuid, update)

    if (update.isComplete || update.isError) scheduleRemoval(update)
})

onBeforeUnmount(() => {
    unsubscribe()
    removalTimers.forEach(timer => clearTimeout(timer))
    removalTimers.clear()
})
</script>

<template>
    <section class="progress-updates">
        <TransitionGroup name="progress-update" tag="div" class="updates-list">
            <article v-for="[uuid, update] in updates" :key="uuid" class="update" :class="{ complete: update.isComplete, error: update.isError }">
                <div class="header">
                    <p>
                        <span class="status" aria-live="polite">{{ update.statusLabel }}</span>
                        <span class="name">{{ update.name }}</span>
                        <span class="message" :title="update.message" aria-live="polite">{{ update.message }}</span>
                    </p>
                    <span class="percent">{{ Math.round(update.progress * 100) }}%</span>
                </div>
                <div
                    class="progress-bar"
                    role="progressbar"
                    :aria-label="`${update.name}: ${Math.round(update.progress * 100)}%`"
                    :aria-valuenow="Math.round(update.progress * 100)"
                    aria-valuemin="0"
                    aria-valuemax="100"
                >
                    <div class="progress-bar-line" :style="{ transform: `scaleX(${update.progress})` }"></div>
                </div>
            </article>
        </TransitionGroup>
    </section>
</template>

<style scoped>
/**** Auto-Scrolling update list ****/
.progress-updates {
    width: 100%;
    min-height: 0;
    flex: 0 1 auto;
    box-sizing: border-box;
    padding: 0.625rem;
    overflow-y: auto;
    max-height: 12.5rem;
    margin-top: auto;
}

.updates-list {
    display: flex;
    flex-direction: column;
    gap: 0.625rem;
}


/**** The actual progress update ****/
.update {
    width: 100%;
    min-width: 0;
    box-sizing: border-box;
    border: 1px solid var(--border);
    border-radius: var(--radius-surface);
    padding: 0.5rem;
    background-color: var(--surface);
    box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.025);

}

.header {
    display: flex;
    align-items: start;
    justify-content: space-between;
    gap: 0.5rem;
    margin-bottom: 0.4375rem;
}

.header p {
    margin: 0;
    min-width: 0;
    font-size: 0.75rem;
    line-height: 1.35;
    text-align: left;
}

.status {
    display: block;
    color: #8ebeff;
    font-size: 0.7rem;
    font-weight: 600;
}

.name {
    display: block;
    overflow: hidden;
    color: var(--text-primary);
    text-overflow: ellipsis;
    white-space: nowrap;
}

.message {
    display: block;
    overflow: hidden;
    color: var(--text-secondary);
    font-size: 0.7rem;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.percent {
    flex: 0 0 auto;
    padding-top: 0.125rem;
    color: #8ebeff;
    font-size: 0.7rem;
    font-variant-numeric: tabular-nums;
}

.progress-bar {
    width: 100%;
    height: 5px;
    background-color: #3c3c3c;
    border-radius: 3px;
    overflow: hidden;

    .progress-bar-line {
        height: 100%;
        transform-origin: left;
        border-radius: inherit;
        background-color: var(--accent);
        transition: transform 0.2s ease;
    }
}


.complete {
    .status {
        color: #83c992;
    }
    
    .progress-bar-line {
        background-color: var(--success);
    }
}

.error {
    .status, .message {
        color: #e58585;
    }
    
    .progress-bar-line {
        background-color: #d65555;
    }
}


/* Animation for progress updates */
.progress-update-enter-active,
.progress-update-leave-active,
.progress-update-move {
    transition: opacity 0.22s ease, transform 0.22s ease;
}

.progress-update-enter-from,
.progress-update-leave-to {
    opacity: 0;
    transform: translateY(-0.375rem);
}
</style>