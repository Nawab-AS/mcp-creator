<script setup lang="ts">
import { computed, ref, toRefs, watch } from 'vue'
import { Selector } from '../components'
import type { SyncedSettings, ModelInfo } from "./SyncedSettings.ts"
import { DeleteModel, DownloadModel } from '../../bindings/mcp-creator/backend/backend.js'

const syncedSettings = defineModel<SyncedSettings>('syncedSettings', { required: true })
const { models } = toRefs(syncedSettings.value)
const shownModels = ref<Map<string, boolean>>(new Map())

// enforce that the filter is a subset of the model statuses
const filterOptions = [
    'Available',
    'Installed',
    'In Use'
] as const satisfies ModelInfo["status"][]
type ModelFilter = typeof filterOptions[number]
const filter = ref<ModelFilter>("Available")

const numInstalledModels = computed(() => {
    let count = 0
    for (const [_, model] of models.value) {
        if (isInstalled(model)) count++
    }
    return count
})

function classifyModel(model: ModelInfo): ModelFilter | null {
    const status = model.status
    if (status === "In Use") return "In Use"
    if (status === "Available" || status === "Downloading") return "Available"
    if (status === "Installed" || status === "Deleting") return "Installed"
    
    // unknown status
    console.warn(`Model ${model.name} has an unknown status: ${status}`)
    return null
}

function isInstalled(model: ModelInfo): boolean {
    return classifyModel(model) === "Installed"
}

// re-classify when the filter changes OR when the models themselves change
// (otherwise new/completed models would not appear until the filter is touched)
watch([filter, models], ([newFilter]) => {
    shownModels.value.clear()
    for (const [_, model] of models.value) {
        const modelClassification = classifyModel(model)
        if (!modelClassification) continue // skip unknown status

        shownModels.value.set(model.name, modelClassification === newFilter)
    }
}, { immediate: true }) // run immediately to initialize shownModels

const numShownModels = computed(() => {
    let count = 0
    for (const shown of shownModels.value.values()) {
        if (shown) count++
    }
    return count
})

async function modifyModel(name: string) {
    const model = models.value.get(name)
    if (!model || model.status.endsWith("ing") || model.status === "In Use") return

    const installed = isInstalled(model)
    try {
        if (installed) await DeleteModel(name)
        else await DownloadModel(name)
    } catch (error) {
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
                TODO: implement import custom model functionality
            </span> -->
        </div>
        <Selector :options="filterOptions" v-model="filter"/>
        <div id="model-list" :class="{ empty: numShownModels === 0 }">
            <template v-for="[name, model] in models" :key="name">
                <div class="model-card" v-if="shownModels.get(name)">
                    <h3>{{ model.name }}</h3>
                    <p>{{ model.description }}</p>
                    <div class="model-meta">
                        <code>{{ model.size_mb }} MB</code>
                        <button
                            class="model-action"
                            :class="{ destructive: isInstalled(model) }"
                            @click="modifyModel(model.name)"
                            :disabled="model.status === 'In Use' || model.status.endsWith('ing')"
                        >
                            <span v-if="model.status.endsWith('ing')">{{ model.status }}...</span>
                            <span v-else>{{ isInstalled(model) ? 'Delete' : 'Install' }}</span>
                        </button>
                    </div>
                </div>
            </template>
        </div>
        <p v-if="numShownModels === 0" class="no-models">
            <span v-if="filter === 'Installed'">No models installed...<br />Try installing one!</span>
            <span v-if="filter === 'Available'">Wow!<br />You actually downloaded all available models.</span>
            <span v-if="filter === 'In Use'">
                <span v-if="numInstalledModels === 0">You can't use models if you haven't installed any!<br />Install one and create a project first!</span>
                <span v-else>No models are currently in use...<br />Try creating a project!</span>
            </span>
        </p>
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
