<script setup lang="ts">
import { Events } from "@wailsio/runtime"
import { onBeforeUnmount, ref } from "vue"

type Update = {
    id: string
    operation: string
    name: string
    status: string
    progress: number
    complete: boolean
    error?: string
}

const updates = ref<Update[]>([])

const unsubscribe = Events.On("progress-update", event => {
    const payload = event.data as unknown
    const update = (Array.isArray(payload) ? payload[0] : payload) as Update
    if (!update || typeof update.id !== "string") return
    const index = updates.value.findIndex(item => item.id === update.id)

    if (index === -1) {
        updates.value.push(update)
    } else {
        updates.value[index] = update
    }

    if (update.complete) {
        setTimeout(() => {
            updates.value = updates.value.filter(item => item.id !== update.id)
        }, 2000)
    } else if (update.error) {
        setTimeout(() => {
            updates.value = updates.value.filter(item => item.id !== update.id)
        }, 4000)
    }
})

onBeforeUnmount(unsubscribe)
</script>

<template>
    <section id="progress-updates" aria-live="polite" aria-label="Model activity">
        <TransitionGroup name="progress-update" tag="div" class="updates-list">
            <article v-for="update in updates" :key="update.id" class="progress-update" :class="{ complete: update.complete, error: update.error }">
                <div class="update-header">
                    <p>
                        <span class="update-status">{{ update.status }}</span>
                        <span class="model-name">{{ update.name }}</span>
                        <span v-if="update.error" class="error-message" :title="update.error">{{ update.error }}</span>
                    </p>
                    <span class="progress-value">{{ Math.round(update.progress * 100) }}%</span>
                </div>
                <div class="progress-bar" :aria-label="`${update.name}: ${Math.round(update.progress * 100)}%`">
                    <div class="progress" :style="{ width: (update.progress * 100) + '%' }"></div>
                </div>
            </article>
        </TransitionGroup>
    </section>
</template>

<style scoped>
#progress-updates {
    width: 100%;
    min-height: 0;
    flex: 0 1 auto;
    box-sizing: border-box;
    padding: 10px;
    overflow-y: auto;
    max-height: 200px;
    margin-top: auto;
}

.updates-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
}

.progress-update {
    width: 100%;
    min-width: 0;
    border: 1px solid var(--border);
    border-radius: var(--radius-surface);
    padding: 8px;
    background-color: var(--surface);
    box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.025);
}

.progress-update-enter-active,
.progress-update-leave-active,
.progress-update-move {
    transition: opacity 0.22s ease, transform 0.22s ease;
}

.progress-update-enter-from,
.progress-update-leave-to {
    opacity: 0;
    transform: translateY(-6px);
}

.update-header {
    display: flex;
    align-items: start;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 7px;
}

.update-header p {
    margin: 0;
    min-width: 0;
    font-size: 0.75rem;
    line-height: 1.35;
    text-align: left;
}

.update-status {
    display: block;
    color: #8ebeff;
    font-size: 0.7rem;
    font-weight: 600;
}

.complete .update-status {
    color: #83c992;
}

.error .update-status,
.error-message {
    color: #e58585;
}

.model-name {
    display: block;
    overflow: hidden;
    color: var(--text-primary);
    text-overflow: ellipsis;
    white-space: nowrap;
}

.progress-value {
    flex: 0 0 auto;
    padding-top: 2px;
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
}

.progress {
    height: 100%;
    border-radius: inherit;
    background-color: var(--accent);
    transition: width 0.2s ease;
}

.complete .progress {
    background-color: var(--success);
}

.error .progress {
    background-color: #d65555;
}

.error-message {
    display: block;
    overflow: hidden;
    font-size: 0.7rem;
    text-overflow: ellipsis;
    white-space: nowrap;
}
</style>