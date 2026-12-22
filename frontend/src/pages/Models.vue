<script setup lang="ts">
import { Events } from "@wailsio/runtime";

import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { Selector } from '../components'

// backend importss
import { DeleteModel, DownloadModel, GetModels, GetProjects } from '../../bindings/mcp-creator/backend/backend.js'
import type { ProjectSummary } from '../../bindings/mcp-creator/backend/models.js'
import type { Model } from '../../bindings/mcp-creator/utils/projects/models.js'

type ModelState = "Downloading" | "Deleting" | "Available" | "Installed"
type ModelFilter = "Available" | "Installed"
type ProgressUpdate = {
    name: string
    message: string
    status: number
}

const models = ref<Model[]>([])
const projects = ref<ProjectSummary[]>([])
const bufferedModels = ref(new Map<string, ModelState>())
const activeOperations = ref(new Map<string, "download" | "delete">())
const activeActions = ref(new Set<string>())
const pinnedFilters = ref(new Map<string, ModelFilter>())
const eventCleanups: Array<() => void> = []
const filter = ref<ModelFilter>("Available")
const isRefreshing = ref(false)
const refreshError = ref("")
let refreshVersion = 0

async function refreshModels(): Promise<boolean> {
    const version = ++refreshVersion
    isRefreshing.value = true
    try {
        const [updatedModels, updatedProjects] = await Promise.all([GetModels(), GetProjects()])
        if (version !== refreshVersion) return false
        models.value = updatedModels
        projects.value = updatedProjects
        refreshError.value = ""
        return true
    } catch (error) {
        if (version === refreshVersion) {
            refreshError.value = "Could not refresh model availability. Please try again."
            console.error("Failed to refresh models and projects:", error)
        }
        return false
    } finally {
        if (version === refreshVersion) isRefreshing.value = false
    }
}

function onProgressUpdate(event: { data: unknown }) {
    const payload = event.data as unknown
    const update = (Array.isArray(payload) ? payload[0] : payload) as ProgressUpdate | undefined
    if (!update || typeof update.name !== "string" || typeof update.message !== "string" ||
        typeof update.status !== "number") return
    if (!models.value.some((model) => model.name === update.name)) return

    if (update.message.startsWith("Downloading")) {
        activeOperations.value.set(update.name, "download")
        activeActions.value.add(update.name)
        if (!pinnedFilters.value.has(update.name)) pinnedFilters.value.set(update.name, filter.value)
        bufferedModels.value.set(update.name, "Downloading")
        return
    }
    if (update.message.startsWith("Deleting")) {
        activeOperations.value.set(update.name, "delete")
        activeActions.value.add(update.name)
        if (!pinnedFilters.value.has(update.name)) pinnedFilters.value.set(update.name, filter.value)
        bufferedModels.value.set(update.name, "Deleting")
        return
    }
    if (update.status === 0 || update.status === 1) return

    const operation = activeOperations.value.get(update.name)
    if (!operation) return

    activeActions.value.delete(update.name)
    activeOperations.value.delete(update.name)
    if (update.status === 2) {
        bufferedModels.value.set(update.name, operation === "download" ? "Installed" : "Available")
        void refreshModels()
    } else if (update.status === 3) {
        bufferedModels.value.delete(update.name)
        pinnedFilters.value.delete(update.name)
        void refreshModels()
    }
}

onMounted(() => {
    eventCleanups.push(Events.On("progress-update", onProgressUpdate))
    void refreshModels()
})

onUnmounted(() => eventCleanups.forEach((cleanup) => cleanup()))

function isInstalled(model: Model): boolean {
    const state = bufferedModels.value.get(model.name)
    if (state === "Installed" || state === "Deleting") return true
    if (state === "Available" || state === "Downloading") return false
    return model.installed
}

function isInUse(modelName: string): boolean {
    return projects.value.some((project) => project.modelUsed === modelName)
}

const visibleModels = computed(() => models.value.filter((item) =>
    pinnedFilters.value.get(item.name) === filter.value ||
    isInstalled(item) === (filter.value === "Installed")
))

watch(filter, async () => {
    if (!await refreshModels()) return
    for (const modelName of bufferedModels.value.keys()) {
        if (!activeActions.value.has(modelName)) bufferedModels.value.delete(modelName)
    }
    pinnedFilters.value.clear()
})

async function modifyModel(name: string) {
    const model = models.value.find((item) => item.name === name)
    if (!model || isRefreshing.value || activeActions.value.has(name)) return

    const installed = isInstalled(model)
    if (installed && isInUse(name)) return

    const operation = installed ? "delete" : "download"
    activeOperations.value.set(name, operation)
    activeActions.value.add(name)
    pinnedFilters.value.set(name, filter.value)
    bufferedModels.value.set(name, operation === "delete" ? "Deleting" : "Downloading")

    try {
        if (operation === "delete") await DeleteModel(name)
        else await DownloadModel(name)
    } catch (error) {
        activeOperations.value.delete(name)
        activeActions.value.delete(name)
        bufferedModels.value.delete(name)
        pinnedFilters.value.delete(name)
        refreshError.value = "Could not start the model action. Please try again."
        console.error(`Failed to start model action for ${name}:`, error)
    }
}
</script>

<template>
    <div id="models">
        <div id="header">
            <h1>Models</h1>
            <!-- <span>
                <button>Import</button>
            </span> -->
        </div>
        <Selector :options="['Available', 'Installed']" v-model="filter"/>
        <p v-if="refreshError" class="model-error" role="alert">{{ refreshError }}</p>
        <div id="model-list" :class="{ empty: visibleModels.length === 0 }">
            <div
                v-for="m in visibleModels"
                :key="m.name"
                class="model-card"
            >
                <h3>{{ m.name }}</h3>
                <p>{{ m.description }}</p>
                <div class="model-meta">
                    <code v-if="m.size_mb">{{ m.size_mb }} MB</code>
                    <button
                        class="model-action"
                        :class="{ destructive: isInstalled(m) }"
                        @click="modifyModel(m.name)"
                        :disabled="isRefreshing || activeActions.has(m.name) || (isInstalled(m) && isInUse(m.name))"
                        :title="isInstalled(m) && isInUse(m.name) ? 'A project is using this model' : undefined"
                    >
                        <span v-if="activeActions.has(m.name)">{{ bufferedModels.get(m.name) }}...</span>
                        <span v-else>{{ isInstalled(m) ? 'Delete' : 'Install' }}</span>
                    </button>
                </div>
            </div>
            <p v-if="visibleModels.length === 0" class="no-models">
                <span v-if="filter === 'Installed'">No models installed...<br />Try installing one!</span>
                <span v-if="filter === 'Available'">Wow!<br />You actually downloaded all available models.</span>
            </p>
        </div>
    </div>
</template>

<style scoped>
#models {
    display: flex;
    flex-direction: column;
    height: 100%;
    overflow: hidden;
}

#header {
    /* flex: 0 0 auto;
    display: flex;
    align-items: center;
    justify-content: space-between; */
    margin: 1.25rem 0.9375rem;
}

#header>h1 {
    font-size: 2rem;
    margin: 0;
}

/* #header button {
    margin-left: 0.625rem;
    padding: 0.3125rem 0.625rem;
    font-size: 1rem;
    border: none;
    border-radius: 5px;
    background-color: #454545;
    color: white;
    cursor: pointer;
    transition-duration: 0.5s;
} */

#status {
    margin: 0 0.625rem 0.5rem;
    color: #b7c6e9;
    font-size: 0.95rem;
}


#model-list {
    flex: 1 1 auto;
    min-height: 0;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(16.25rem, 1fr));
    gap: 0.75rem;
    padding: 1rem;
    overflow-y: auto;
    align-content: start;
}

#model-list.empty {
    display: flex;
    align-items: center;
    justify-content: center;
}

.no-models {
    width: min(100%, 35.3125rem);
    color: #888;
    text-align: center;
    font-size: 1.2rem;
    margin: 0;
}

.model-card {
    display: flex;
    flex-direction: column;
    min-height: 11.625rem;
    padding: 0.875rem;
    width: 100%;
    box-sizing: border-box;
    border: 1px solid #414141;
    border-radius: 6px;
    background-color: #242424;
    box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.025);
    transition: border-color 0.2s ease, background-color 0.2s ease, transform 0.2s ease, box-shadow 0.2s ease;
    cursor: pointer;
}

.model-card:hover {
    border-color: #5c5c5c;
    background-color: #292929;
    transform: translateY(-1px);
}

.model-card h3 {
    margin: 0;
    min-height: 2.6rem;
    color: #f3f6fb;
    font-size: 1rem;
    font-weight: 600;
    line-height: 1.3;
    text-align: left;
    overflow-wrap: anywhere;
}

.model-card p {
    text-align: left;
    margin: 0.625rem 0 0;
    color: #bdbdbd;
    display: -webkit-box;
    font-size: 0.875rem;
    line-height: 1.45;
    line-clamp: 3;
    -webkit-line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
    text-overflow: ellipsis;
}

.model-meta {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.625rem;
    min-height: 1.625rem;
    margin-top: auto;
    padding-top: 0.75rem;
    border-top: 1px solid rgba(255, 255, 255, 0.08);
}

.model-meta code {
    padding: 0.1875rem 0.4375rem;
    border: 1px solid #4e4e4e;
    border-radius: 3px;
    background-color: #1b1b1b;
    color: #c8d8ee;
    font-family: inherit;
    font-size: 0.75rem;
    font-weight: 600;
}

.model-action {
    padding: 0.3125rem 0.5625rem;
    border: 1px solid #176dcf;
    border-radius: 4px;
    background-color: #004f94;
    color: #fff;
    font: inherit;
    font-size: 0.75rem;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.2s ease, border-color 0.2s ease;
}

.model-action:hover {
    border-color: #298fff;
    background-color: #176dcf;
}

.model-action.destructive {
    border-color: #8f2424;
    background-color: #6d1d1d;
}

.model-action.destructive:hover {
    border-color: #d14343;
    background-color: #9f2929;
}

.model-action:disabled {
    border-color: #4e4e4e;
    background-color: #3c3c3c;
    color: #9b9b9b;
    cursor: not-allowed;
}

.model-error {
    margin: 0 1rem;
    color: #ff8a8a;
}

@media (max-width: 35rem) {
    #header {
        margin: 1rem 0.75rem;
    }

    #header>h1 {
        font-size: 1.6rem;
    }

    #model-list {
        grid-template-columns: minmax(0, 1fr);
        padding: 0.75rem;
    }
}

</style>
