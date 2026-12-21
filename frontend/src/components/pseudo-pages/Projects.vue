<script setup lang="ts">
import { ref, onBeforeUnmount, onMounted, toRaw, watch } from 'vue'
import SideModal from '../sideModal.vue'

import { Events } from '@wailsio/runtime'
import { CreateProject, DeleteProject as DeleteProjectFunc, GetAvailablePort, GetModels, GetProjectLANPassword, GetProjects, ModifyProject, ReindexProject as ReindexProjectFunc, SelectDirDialog } from '../../../bindings/mcp-creator/backend/backend'
import type { ProjectSummary } from '../../../bindings/mcp-creator/backend/models'

const projects = ref<ProjectSummary[]>([])
const models = ref<string[]>([])

onMounted(async () => await refreshProjects())

async function refreshProjects() {
    projects.value = await GetProjects()
    await refreshModels()
    projects.value.sort((a, b) => {
        if (a.star && !b.star) return -1
        if (!a.star && b.star) return 1
        return a.name.localeCompare(b.name)
    })
}

async function refreshModels() {
    models.value = (await GetModels()).filter(m => m.installed).map(m => m.name)
}

const unsubscribeModelEvents = [
    Events.On("completed", event => {
        const [operation] = event.data as [string, string]
        if (operation === "model-download" || operation === "model-delete") {
            void refreshModels()
        }
    }),
]

onBeforeUnmount(() => {
    unsubscribeModelEvents.forEach((unsubscribe) => unsubscribe())
})

function friendlyDate(dateString: string) {
    const date = new Date(dateString)
    const now = new Date()
    const diffInSeconds = Math.floor((now.getTime() - date.getTime()) / 1000)

    if (diffInSeconds < 60) {
        return `Less than a minute ago`
    } else if (diffInSeconds < 60*60) {
        return `${Math.floor(diffInSeconds / 60)} minutes ago`
    } else if (diffInSeconds < 60*60*24) {
        return `${Math.floor(diffInSeconds / 3600)} hours ago`
    } else if (diffInSeconds < 60*60*24*7) {
        return `${Math.floor(diffInSeconds / 86400)} days ago`
    } else if (diffInSeconds < 60*60*24*7*4) {
        return `${Math.floor(diffInSeconds / 604800)} weeks ago`
    } else if (diffInSeconds < 60*60*24*7*4*12) {
        return `${Math.floor(diffInSeconds / 2592000)} months ago`
    } else {
        return date.toLocaleDateString()
    }
}

const settingsModal = ref<{
    open: boolean,
    saving: boolean,
    error: string,

    LANEnabled: boolean,
    LANPassword: string,
} & (
    | {type: null, original?: never, modified?: never}
    | {type: 'Modify', original: ProjectSummary, modified: ProjectSummary}
    | {type: 'Create', original?: never, modified: ProjectSummary}
)>({
    open: false,
    type: null,
    saving: false,
    error: '',
    LANEnabled: false,
    LANPassword: '',
})

watch(
    () =>  settingsModal.value.type !== 'Modify' ?  settingsModal.value.modified : null,
    () => { settingsModal.value.error = '' },
    { deep: true }
)


async function toggleStar(projectID: string) {
    const project = projects.value.find(p => p.id === projectID)
    if (!project) return

    project.star = !project.star
    const result = await ModifyProject(projectID, 'star', project.star)
    if (result.IsErr) {
        project.star = !project.star // revert change
        return console.error(`Failed to modify project: ${result.Message}`)
    }
}

async function openSettingsModal(type: typeof settingsModal.value.type, projectID?: string) {
    if (type === 'Modify') {
        if (!projectID) return console.error('Project ID is required for modifying a project')
        const project = projects.value.find(p => p.id === projectID) as ProjectSummary | undefined
        if (!project) return console.error(`Project with ID ${projectID} not found`)
        const LANPassword = await GetProjectLANPassword(projectID)

        settingsModal.value = {
            open: true,
            type: 'Modify',
            saving: false,
            error: '',

            original: project,
            modified: structuredClone(toRaw(project)) as ProjectSummary,

            LANEnabled: !!LANPassword,
            LANPassword: LANPassword || '',
        }
        

    } else if (type === 'Create') {
        settingsModal.value = {
            open: true,
            type: 'Create',
            saving: false,
            error: '',

            modified: {
                id: '',
                name: '',
                path: '',
                star: false,
                lastModified: new Date().toISOString(),
                modelUsed: '',
                port: await GetAvailablePort(),
            } as ProjectSummary,

            LANEnabled: false,
            LANPassword: '',
        }
    } else {
        console.error(`Invalid modal type: ${type}`)
    }
}

async function onSettingsModalClose(cancelled: boolean, forceOpen: () => void): Promise<void> {
    const activeModal = settingsModal.value
    const resetSettingsModal = () => {
        settingsModal.value = {
            open: false,
            type: null,
            saving: false,
            error: '',
            LANEnabled: false,
            LANPassword: '',
        }
    }

    if (cancelled) {
        resetSettingsModal()
        return
    }

    if (!activeModal.open || activeModal.saving || activeModal.type === null) {
        forceOpen()
        return
    }

    activeModal.saving = true
    const LANPassword = activeModal.LANEnabled ? activeModal.LANPassword : ''
    if (activeModal.LANEnabled && !LANPassword) {
        activeModal.error = 'LAN password: Password is required when LAN is enabled'
        forceOpen()
        activeModal.saving = false
        return
    }

    try {
        if (activeModal.type === 'Create') {
            const response = await CreateProject(
                activeModal.modified.name,
                activeModal.modified.path,
                activeModal.modified.modelUsed,
                activeModal.modified.port,
                LANPassword
            )

            if (response.IsErr) {
                activeModal.error = response.Message
                forceOpen()
                return
            }

            activeModal.open = false
            return

        } else if (activeModal.type === 'Modify') {
            const project = projects.value.find(p => p.id === activeModal.modified.id)

            if (!project) { // unlikely but just in case
                activeModal.open = false
                return
            }

            const properties: Array<[string, string | number | boolean]> = [
                ['name', project.name],
                ['star', project.star],
                ['model', project.modelUsed],
                ['port', project.port],
                ['LANPassword', LANPassword],
            ]
            
            for (const [name, value] of properties) {
                if (name === 'LANPassword' && !activeModal.LANEnabled) continue
                const currentValue = name === 'model' ? project.modelUsed : project[name as 'star' | 'port']
                if (currentValue !== value) {
                    const result = await ModifyProject(project.id, name, value)
                    if (result.IsErr) {
                        activeModal.error = result.Message
                        forceOpen()
                        return
                    }
                }
            }

            activeModal.open = false
        }
    } finally {
        await refreshProjects()
        activeModal.saving = false
    }
}

async function selectProjectDirectory(title: string) {
    if (settingsModal.value.type !== 'Create') return

    const selectedDirectory = await SelectDirDialog(title)
    if (selectedDirectory) {
        settingsModal.value.modified.path = selectedDirectory
    }
}

async function DeleteProject(projectID: string) {
    const project = projects.value.find(item => item.id === projectID)
    if (!project) return console.error(`Project with ID ${projectID} not found`)

    const result = await DeleteProjectFunc(project.id)
    if (result.IsErr) {
        settingsModal.value.error = result.Message
        return
    }
    settingsModal.value.open = false
    await refreshProjects()
}

async function ReindexProject(projectID: string) { // TODO: review
    settingsModal.value.open = false
    const project = projects.value.find(item => item.id === projectID)
    if (project) ReindexProjectFunc(project.id)
    await refreshProjects()
}

</script>

<template>
    <div id="projects">
        <div id="header">
            <h1>Projects</h1>
            <span id="buttons">
                <button class="create" @click="openSettingsModal('Create')" :disabled="models.length === 0">Create</button>
            </span>
        </div>

        <table id="project-list">
            <colgroup>
                <col style="width: 8%;">
                <col style="width: 7%;">
                <col style="width: 31%;">
                <col style="width: 26%;">
                <col style="width: 20%;">
                <col style="width: 8%;">
            </colgroup>
            <thead>
                <tr id="table-header">
                    <th class="padding"></th>
                    <th><img src="../../assets/images/star.svg" alt="starred" class="star"></th>
                    <th>Name</th>
                    <th>Modified</th>
                    <th>Model</th>
                    <th class="padding"></th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="project in projects" :key="project.id">
                    <td class="padding"></td>
                    <td @click="toggleStar(project.id)">
                        <img src="../../assets/images/star.svg" alt="starred" 
                            :class="{ 'unstarred': !project.star, 'star': true }">
                    </td>
                    <td class="project-name">
                        {{ project.name }} <br/>
                        <p class="path"> <span> <code>/{{ project.path }}</code> </span> </p>
                    </td>
                    <td>{{ friendlyDate(project.lastModified) }}</td>
                    <td>{{ project.modelUsed }}</td>
                    <td @click="openSettingsModal('Modify', project.id)">
                        <img src="../../assets/images/options.svg" alt="options" class="options">
                    </td>
                </tr>
            </tbody>
        </table>
        <p v-if="projects.length === 0" id="no-projects">
            <br><br>
            <span v-if="models.length === 0">You can't create a project without downloading a model first!<br>Head over to the models page to download one.</span>
            <span v-else>No projects (yet)<br />You should create one!</span>
        </p>

        <!-- settings modal -->
        <SideModal :open="settingsModal.open" :busy="settingsModal.saving" :beforeClose="onSettingsModalClose">
            <h2>{{ settingsModal.type }} Project</h2>
            <br />
            <div v-if="settingsModal.modified" id="project-settings">
                <div id="project-name">
                    <label for="project-name">Project Name</label>
                    <input type="text" v-model.trim="settingsModal.modified.name" placeholder="My New Project" maxlength="128"/>
                    <p class="error" v-if="settingsModal.error.startsWith('name: ')">{{ settingsModal.error.slice('name: '.length) }}</p>
                    <br v-else/>
                </div>
                <br />

                <label for="project-path">Project Folder</label>
                <div id="project-path">
                    <input type="text" v-model="settingsModal.modified.path" readonly placeholder="Select a project folder"/>
                    <button v-if="settingsModal.type === 'Create'" @click="selectProjectDirectory('Select your project folder')">Browse</button>
                </div>
                <p class="error" v-if="settingsModal.error.startsWith('path: ')">{{ settingsModal.error.slice('path: '.length) }}</p>
                <br />

                <div id="project-model">
                    <label for="project-model">Model</label>
                    <select v-model="settingsModal.modified.modelUsed">
                        <option default value="" disabled>Select a model</option>
                        <option v-for="model in models" :key="model" :value="model">{{ model }}</option>
                    </select>
                </div>
                <p class="error" v-if="settingsModal.error.startsWith('model: ')">{{ settingsModal.error.slice('model: '.length) }}</p>
                <br />

                <details id="project-advanced">
                    <summary>Advanced Options</summary>
                    <br />
                    <div id="project-port">
                        <span>
                            <label for="project-port">Port</label>
                            <input type="number" id="project-port" v-model.number="settingsModal.modified.port"/>
                        </span>
                        <p class="error" v-if="settingsModal.error.startsWith('port: ')">{{ settingsModal.error.slice('port: '.length) }}</p>
                    </div>
                    <br />
                    <div id="project-lan">
                        <label for="project-lan-enabled">Expose to LAN</label>
                        <input id="project-lan-enabled" type="checkbox" v-model="settingsModal.LANEnabled" />
                        <div v-if="settingsModal.LANEnabled" class="lan-password">
                            <label for="project-lan-password">Password</label>
                            <input id="project-lan-password" type="text" autocomplete="off" v-model="settingsModal.LANPassword" placeholder="Enter a LAN password" maxlength="64" />
                            <p class="error" v-if="settingsModal.error.startsWith('LAN password: ')">{{ settingsModal.error.slice('LAN password: '.length) }}</p>
                            <p v-else>8-64 characters, including uppercase, lowercase, a number, and a symbol.</p>
                        </div>
                    </div>
                </details>
                <p class="error" v-if="settingsModal.error && !settingsModal.error.startsWith('name: ') && !settingsModal.error.startsWith('path: ') && !settingsModal.error.startsWith('model: ') && !settingsModal.error.startsWith('port: ') && !settingsModal.error.startsWith('LAN password: ')">{{ settingsModal.error }}</p>
                <br v-else/><br />
                <span v-if="settingsModal.type === 'Modify'" class="project-actions">
                    <button type="button" id="reindex" @click="ReindexProject(settingsModal.modified.id)">Reindex</button>
                    <button type="button" id="delete" @click="DeleteProject(settingsModal.modified.id)">Delete</button>
                </span>
            </div>
        </SideModal>
    </div>
</template>

<style scoped>
#header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin: 1.25rem 0.9375rem;
}

#header>h1, h2 {
    font-size: 2rem;
    margin: 0;
}

#header button.create {
    background-color: var(--accent-deep);
    border: 1px solid var(--accent);
    color: white;
}

#header button {
    margin-left: 0.625rem;
    padding: 0.3125rem 0.625rem;
    font-size: 1rem;
    border: none;
    border-radius: 5px;
    cursor: pointer;
    transition-duration: 0.5s;
}

#header button.create[disabled] {
    background-color: #454545;
    border: 1px solid #454545;
    color: #888;
    cursor: not-allowed;
}

#project-settings {
    width: 100%;
}

#project-name {
    display: flex;
    flex-direction: column;
    margin-top: 0.3125rem;
}

#project-name input {
    outline: none;
    border: 1px solid #454545;
    border-radius: 5px;
    padding: 0.3125rem 0.625rem;
    width: 100%;
    background-color: transparent;
    color: white;
    font-size: 0.8rem;
}


#project-path {
    display: flex;
    gap: 0.3125rem;
    margin-top: 0.3125rem;
}

#project-path input {
    flex: 1;
    min-width: 0;
    outline: none;
    direction: rtl;
    text-align: left;
    padding: 0.3125rem 0.75rem;
    border: 1px solid #454545;
    border-radius: 5px;
    background-color: #242424;
    color: white;
    font-size: 0.9rem;
}

#project-path button {
    padding: 0.3125rem 0.75rem;
    border: none;
    border-radius: 5px;
    cursor: pointer;
    background-color: #454545;
    color: white;
    font-size: 0.9rem;
}

#project-model {
    display: flex;
    flex-direction: column;
    gap: 0.625rem;
}

#project-model select {
    outline: none;
    border: 1px solid #454545;
    border-radius: 5px;
    padding: 0.3125rem 0.625rem;
    width: 100%;
    font-size: 0.8rem;
    color: white;
    background-color: #242424;
}

p.error {
    color: #b71c1c;
    font-size: 0.8rem;
    margin: 0.1rem 0 0 0;
}

#project-advanced {
    margin-top: 0.625rem;
    border: 1px solid #454545;
    border-radius: 5px;
    padding: 0.5rem 1rem 0.5rem 0.5rem;
}

#project-port label, #project-port p.error {
    margin-left: 1.25rem;
}

#project-port input {
    margin-left: 1rem;
    outline: none;
    border: 1px solid #454545;
    border-radius: 5px;
    padding: 0.5rem 0.75rem;
    width: 7.5rem;
    text-align: left;
    font-size: 0.8rem;
    color: white;
    background-color: #242424;
}

#project-lan {
    display: grid;
    grid-template-columns: 1fr auto;
    align-items: center;
    gap: 0.5rem;
    margin: 0.875rem 0 0 1.25rem;
}

#project-lan-enabled {
    accent-color: var(--accent);
}

.lan-password {
    grid-column: 1 / -1;
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
    width: 100%;
    margin-top: 0.625rem;
    margin-left: 5%;
}

.lan-password input {
    box-sizing: border-box;
    width: 95%;
    padding: 0.375rem 0.5rem;
    outline: none;
    border: 1px solid #454545;
    border-radius: 4px;
    background: #242424;
    color: white;
}

.lan-password p:not(.error) {
    margin: 0;
    color: #aaa;
    font-size: 0.75rem;
}

table {
    width: 100%;
    border-collapse: separate;
    border-spacing: 0 0.625rem;
    table-layout: fixed;
}

th, td {
    text-align: left;
    padding: 0.3125rem 0.625rem;
}

th {
    border: 1px solid #454545;
    background-color: #242424;
    font-size: 1rem;
}

th.padding {
    border-right: none;
    border-left: none;
}

tr {
    transition-duration: 0.3s;
}

td {
    font-size: 0.95rem;
}

tbody tr:hover {
    background-color: #2a2a2a;
}


.star, .options {
    transition-duration: 0.2s;
}

.star {
    scale: 0.8;
}

.star.unstarred, .options {
    opacity: 0;
}

td:hover>img.star {
    opacity: 0.9;
}

td:hover>img.star.unstarred, tr:hover>td>img.options {
    opacity: 0.4;
}

td.project-name {
    font-size: 1rem;
}

td.project-name>p.path {
    margin: 0;
    font-size: 0.8rem;
    color: #888;
    max-width: min-content;

    display: flex;
    flex-direction: row-reverse;
    overflow: hidden;
    white-space: nowrap;
    -webkit-mask-image: linear-gradient(to right, transparent 0%, #000 0.9375rem);
    mask-image: linear-gradient(to right, transparent 0%, #000 0.9375rem);
}


#no-projects {
    text-align: center;
    font-size: 1.2rem;
    color: #888;
    margin-top: 6.25rem;
}

.project-actions {
    display: flex;
    gap: 0.625rem;
    margin-top: 1rem;
    padding-bottom: 0.75rem;
}

.project-actions > button {
	padding: 0.3125rem 0.625rem;
	font-size: 1rem;
	border: none;
	border-radius: 5px;
	cursor: pointer;
	transition-duration: 0.5s;
}

button#reindex {
    background-color: #454545;
    color: white;
}

button#delete {
    background-color: #b71c1c;
    color: white;
}

</style>