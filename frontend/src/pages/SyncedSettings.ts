import type { Model } from '../../bindings/mcp-creator/utils/projects/models'
import type { ProjectSummary } from '../../bindings/mcp-creator/backend/models'


type SyncedSettings = {
    modelsList: Model[]
    projectsList: ProjectSummary[]
    ActiveProgressions: Record<string, number>
};

export default SyncedSettings;