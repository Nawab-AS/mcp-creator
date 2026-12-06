<script setup lang="ts">
import { Events } from "@wailsio/runtime"
import { onBeforeUnmount, ref } from "vue"
import { GetProgressStatusDetails } from "../../bindings/mcp-creator/backend/backend"
import type { ProgressStatusDetails } from "../../bindings/mcp-creator/backend/models"

type Update = {
    uuid: string
    name: string
    message: string
    status: number
    progress: number
    statusDetails?: ProgressStatusDetails
}

const updates = ref<Update[]>([])
const removalTimers = new Map<string, ReturnType<typeof setTimeout>>()
const statusDetailsCache = new Map<number, Promise<ProgressStatusDetails>>()

const getStatusDetails = (status: number) => {
    let details = statusDetailsCache.get(status)
    if (!details) {
        details = GetProgressStatusDetails(status)
        statusDetailsCache.set(status, details)
    }
    return details
}

const scheduleRemoval = (update: Update) => {
    const existingTimer = removalTimers.get(update.uuid)
    if (existingTimer) {
        clearTimeout(existingTimer)
        removalTimers.delete(update.uuid)
    }
    const details = update.statusDetails
    if (!details?.isComplete && !details?.isError) return

    const timer = setTimeout(() => {
        updates.value = updates.value.filter(item => item.uuid !== update.uuid)
        removalTimers.delete(update.uuid)
    }, details.isComplete ? 2000 : 4000)
    removalTimers.set(update.uuid, timer)
}

const resolveStatusDetails = (update: Update) => {
    getStatusDetails(update.status).then(details => {
        const index = updates.value.findIndex(item => item.uuid === update.uuid)
        if (index === -1 || updates.value[index].status !== update.status) return
        const resolvedUpdate = { ...updates.value[index], statusDetails: details }
        updates.value[index] = resolvedUpdate
        scheduleRemoval(resolvedUpdate)
    })
}

const unsubscribe = Events.On("progress-update", event => {
    const payload = event.data as unknown
    const update = (Array.isArray(payload) ? payload[0] : payload) as Update
    if (!update || typeof update.uuid !== "string" || typeof update.status !== "number") return
    const index = updates.value.findIndex(item => item.uuid === update.uuid)
    const previousUpdate = index === -1 ? undefined : updates.value[index]
    const normalizedUpdate: Update = {
        ...update,
        progress: Number.isFinite(update.progress) ? Math.min(1, Math.max(0, update.progress)) : 0,
        statusDetails: previousUpdate?.status === update.status ? previousUpdate.statusDetails : undefined,
    }

    if (index === -1) {
        updates.value.push(normalizedUpdate)
    } else {
        updates.value[index] = normalizedUpdate
    }

    if (normalizedUpdate.statusDetails) scheduleRemoval(normalizedUpdate)
    else resolveStatusDetails(normalizedUpdate)
})

onBeforeUnmount(() => {
    unsubscribe()
    removalTimers.forEach(timer => clearTimeout(timer))
    removalTimers.clear()
})
</script>

<template>
    <section id="progress-updates" aria-live="polite" aria-label="Model activity">
        <TransitionGroup name="progress-update" tag="div" class="updates-list">
            <article v-for="update in updates" :key="update.uuid" class="progress-update" :class="{ complete: update.statusDetails?.isComplete, error: update.statusDetails?.isError }">
                <div class="update-header">
                    <p>
                        <span class="update-status">{{ update.statusDetails?.label ?? "Working" }}</span>
                        <span class="model-name">{{ update.name }}</span>
                        <span v-if="update.message" class="update-message" :class="{ 'error-message': update.statusDetails?.isError }" :title="update.message">{{ update.message }}</span>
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

.progress-update {
    width: 100%;
    min-width: 0;
    border: 1px solid var(--border);
    border-radius: var(--radius-surface);
    padding: 0.5rem;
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
    transform: translateY(-0.375rem);
}

.update-header {
    display: flex;
    align-items: start;
    justify-content: space-between;
    gap: 0.5rem;
    margin-bottom: 0.4375rem;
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

.update-message {
    display: block;
    overflow: hidden;
    color: var(--text-secondary);
    font-size: 0.7rem;
    text-overflow: ellipsis;
    white-space: nowrap;
}
</style>