import type { Model } from '../../bindings/mcp-creator/utils/projects/models'
import type { ProjectSummary, ProgressUpdate } from '../../bindings/mcp-creator/backend/models'

type SyncedSettings = {
    modelsList: Model[]
    projectsList: ProjectSummary[]
    updates: Map<string, ProgressUpdate> // UUID -> Update
};

export type { SyncedSettings, ProgressUpdate };