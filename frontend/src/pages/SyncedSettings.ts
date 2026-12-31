import { Events } from '@wailsio/runtime'
import type { ProjectSummary, Model as RawModelInfo } from '../../bindings/mcp-creator/backend/models'
import { reactive } from 'vue'
import { GetModelsSnapshot, GetProjectsSnapshot } from '../../bindings/mcp-creator/backend/backend'

// project status values come from the engine as plain strings ("Online",
// "Offline", ...) — no numeric mapping needed here

type ModelInfo = {
    name: string
    description: string
    status: "Downloading" | "Deleting" | "Available" | "Installed" | "In Use"
    
    size_mb: number
    params: number
    downloads: string[][]
}

function isModelInstalled(model: ModelInfo): boolean {
    return model.status === "Installed" || model.status === "In Use"
}

type SyncedSettings = {
    models: Map<string, ModelInfo> // model name -> Model
    projects: ProjectSummary[]
}

class SyncedSettingsManager {
    #unsubscribe: () => void
    syncedSettings: SyncedSettings

    constructor(syncedSettings: SyncedSettings) {
        this.#unsubscribe = () => {}
        this.syncedSettings = syncedSettings
    }
    
    start() {
        this.#unsubscribe = Events.On("request-sync", this.sync)
        this.sync()
    }

    stop() {
        this.#unsubscribe()
    }

    sync = async () => { // refresh models and projects
        // concurrent await for backend
        const [rawModels, rawProjects]: [RawModelInfo[], ProjectSummary[]] = await Promise.all([
            GetModelsSnapshot(),
            GetProjectsSnapshot(),
        ])

        let ModelsListTemp: SyncedSettings["models"] = new Map()
        let ProjectsListTemp: SyncedSettings["projects"] = []

        // update models list
        for (const model of rawModels) {
            let status = "Available" as ModelInfo["status"] // default as Available
            if (model.IsDeleting) status = "Deleting"
            else if (model.IsDownloading) status = "Downloading"
            else if (model.installed) status = "Installed" // only mark as installed if not undergoing an operation

            ModelsListTemp.set(model.name, { ...model, status: status } as ModelInfo)
        }

        // update projects list and set applicable models as 'In Use'
        for (const project of rawProjects) {
            ProjectsListTemp.push(project)
            let modelInfo = ModelsListTemp.get(project.modelUsed)
            if (!modelInfo) continue // model not found in list
            if (modelInfo.status === "Installed")  modelInfo.status = "In Use"
        }

        this.syncedSettings.models = ModelsListTemp
        this.syncedSettings.projects = ProjectsListTemp
    }
}

function createSyncedSettings(): [SyncedSettings, SyncedSettingsManager] {
    const syncedSettings = reactive<SyncedSettings>({
        models: new Map(),
        projects: [],
    })

    const manager = new SyncedSettingsManager(syncedSettings)

    return [syncedSettings, manager]
}

// exported at their declarations above
export { createSyncedSettings, SyncedSettingsManager, isModelInstalled }
export type { SyncedSettings, ModelInfo, ProjectSummary }