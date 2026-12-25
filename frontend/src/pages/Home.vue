<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Events } from '@wailsio/runtime'
import { CopyToClipboard, GetProjects } from '../../bindings/mcp-creator/backend/backend'
import type { ProjectSummary } from '../../bindings/mcp-creator/backend/models'

// Keep these values aligned with StatusType in utils/projects/mcp-server/status.go.
const SERVER_STATUS = { // TODO: remove
    UNKNOWN: 0,
    ONLINE: 1,
    OFFLINE: 2,
    INDEXING: 3,
    ERROR: 4,
    STARTING: 5,
    STOPPING: 6,
} as const

const projects = ref<ProjectSummary[]>([])
const loading = ref(true)
const error = ref('')

const runningProjects = computed(() => projects.value.filter(project => project.status === SERVER_STATUS.ONLINE))

async function refreshProjects() {
    try {
        projects.value = await GetProjects()
        error.value = ''
    } catch (cause) {
        error.value = cause instanceof Error ? cause.message : 'Unable to load projects'
    } finally {
        loading.value = false
    }
}

const unsubscribeStatus = Events.On('project-status', event => {
    const [projectID, status] = event.data as [string, number]
    const project = projects.value.find(item => item.id === projectID)
    if (project) {
        project.status = status
        void refreshProjects()
    } else {
        refreshProjects()
    }
})

onMounted(refreshProjects)
onBeforeUnmount(unsubscribeStatus)

function statusLabel(status?: number) { // TODO: remove
    switch (status) {
        case SERVER_STATUS.ONLINE:
            return 'Online'
        case SERVER_STATUS.OFFLINE:
            return 'Offline'
        case SERVER_STATUS.INDEXING:
            return 'Indexing'
        case SERVER_STATUS.ERROR:
            return 'Error'
        case SERVER_STATUS.STARTING:
            return 'Starting'
        case SERVER_STATUS.STOPPING:
            return 'Stopping'
        default:
            return 'Unknown'
    }
}
</script>

<template>
    <div id="home">
        <header class="page-header">
            <div>
                <h1>Server overview</h1>
            </div>
            <div class="status-summary">
                <span class="status-dot" :class="{ inactive: runningProjects.length === 0 }"></span>
                <span><strong>{{ runningProjects.length }}/{{ projects.length }}</strong> servers running</span>
            </div>
        </header>

        <section class="server-list" aria-label="Running servers">
            <p v-if="loading" class="message">Loading projects...</p>
            <p v-else-if="error" class="message error-message">{{ error }}</p>
            <p v-else-if="projects.length === 0" class="message">No projects yet.</p>
            <template v-else>
                <article v-for="project in projects" :key="project.name" class="server-card">
                    <div class="server-heading">
                        <span class="server-icon">{{ project.name.charAt(0).toUpperCase() }}</span>
                        <div>
                            <h2>{{ project.name }}</h2>
                            <p>{{ project.path }}</p>
                        </div>
                    </div>
                    <div class="server-details">
                        <span class="running-status" :class="{
                            inactive: project.status === SERVER_STATUS.OFFLINE || project.status === SERVER_STATUS.ERROR,
                            unknown: project.status === SERVER_STATUS.UNKNOWN
                        }">
                            <span class="status-dot"></span>{{ statusLabel(project.status) }}
                        </span>
                        <code @click="CopyToClipboard(`http://localhost:${project.port}/mcp`)">Streamable HTTP: http://localhost:{{ project.port }}/mcp</code>
                        <span v-if="project.exposedToLAN" class="lan-badge" >Exposed to LAN</span>
                    </div>
                </article>
            </template>
        </section>
    </div>
</template>

<style scoped>
#home {
    display: flex;
    flex-direction: column;
    min-height: 100%;
    box-sizing: border-box;
    padding: 1.25rem 1rem;
}

.page-header {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 1rem;
    margin-bottom: 1.5rem;
}

h1, h2, p {
    margin-top: 0;
}

h1 {
    margin-bottom: 0;
    color: #f3f6fb;
    font-size: 2rem;
}

.status-summary, .running-status {
    display: inline-flex;
    align-items: center;
    gap: 0.4375rem;
}

.status-summary {
    padding: 0.4375rem 0.625rem;
    border: 1px solid #315f38;
    border-radius: 5px;
    background-color: #1f3222;
    color: #c9ebce;
    font-size: 0.875rem;
    white-space: nowrap;
}

.status-summary strong {
    color: #fff;
}

.status-dot {
    display: inline-block;
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background-color: #55bd62;
    box-shadow: 0 0 0 3px rgba(85, 189, 98, 0.14);
}

.status-dot.inactive {
    background-color: #777;
    box-shadow: none;
}

.server-list {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(17.5rem, 1fr));
    gap: 0.75rem;
    max-width: 53.75rem;
}

.message {
    margin: 0.5rem 0;
    color: #bdbdbd;
}

.error-message {
    color: #e58585;
}

.server-card {
    min-height: 9.375rem;
    padding: 1rem;
    box-sizing: border-box;
    border: 1px solid #414141;
    border-radius: 6px;
    background-color: #242424;
    box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.025);
}

.server-heading {
    display: flex;
    align-items: flex-start;
    gap: 0.75rem;
}

.server-icon {
    display: grid;
    place-items: center;
    flex: 0 0 auto;
    width: 2rem;
    height: 2rem;
    border: 1px solid #59677a;
    border-radius: 5px;
    background-color: #2b323c;
    color: #d7e7ff;
    font-size: 0.875rem;
    font-weight: 700;
}

h2 {
    margin-bottom: 0.3125rem;
    color: #f3f6fb;
    font-size: 1rem;
    font-weight: 600;
}

.server-heading p {
    margin-bottom: 0;
    color: #bdbdbd;
    font-size: 0.875rem;
}

.server-details {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.625rem;
    margin-top: 1.625rem;
    padding-top: 0.75rem;
    border-top: 1px solid rgba(255, 255, 255, 0.08);
}

.lan-badge {
    display: inline-flex;
    align-items: center;
    padding: 0.25rem 0.5rem;
    border: 1px solid #735b28;
    border-radius: 4px;
    background: #1f3222;
    color: #f0c66c;
    font-size: 0.75rem;
    border-color: #315f38;
    color: #c9ebce;
}

.server-details code {
    cursor: pointer;
}

.running-status {
    color: #a9dcae;
    font-size: 0.8rem;
    font-weight: 600;
}

.running-status .status-dot {
    width: 6px;
    height: 6px;
    box-shadow: none;
}

.running-status.inactive {
    color: #e58585;
}

.running-status.inactive .status-dot {
    background-color: #e58585;
}

.running-status.unknown {
    color: #bdbdbd;
}

.running-status.unknown .status-dot {
    background-color: #777;
}

code {
    padding: 0.25rem 0.4375rem;
    border: 1px solid #4e4e4e;
    border-radius: 3px;
    background-color: #1b1b1b;
    color: #c8d8ee;
    font-family: inherit;
    font-size: 0.75rem;
    font-weight: 600;
}

@media (max-width: 35rem) {
    #home {
        padding: 1rem 0.75rem;
    }

    .page-header {
        align-items: flex-start;
        flex-direction: column;
        margin-bottom: 1.125rem;
    }

    h1 {
        font-size: 1.6rem;
    }
}
</style>