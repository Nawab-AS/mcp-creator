<script setup lang="ts">
import { ref, onBeforeUnmount, onMounted, toRaw, watch } from 'vue'
import SideModal from '../sideModal.vue'

import { Events } from '@wailsio/runtime'
import { CreateProject, DeleteProject as DeleteProjectFunc, GetAvailablePort, GetModels, GetProjectLANPassword, GetProjects, ModifyProject, ReindexProject as ReindexProjectFunc, SelectDirDialog } from '../../../bindings/mcp-creator/backend/backend'
import type { ProjectSummary } from '../../../bindings/mcp-creator/backend/models'

const projects = ref<ProjectSummary[]>([])
const models = ref<string[]>([])

onMounted(async () => await refreshProjects(false))

async function refreshProjects(soft=true) {
    projects.value = await GetProjects()
    await refreshModels()
    if (soft) return
    projects.value.sort((a, b) => {
        if (a.star && !b.star) return -1
        if (!a.star && b.star) return 1
        return a.name.localeCompare(b.name)
    })
}

async function refreshModels() {
    models.value = await GetModels().then(models => models.filter(m => m.installed).map(m => m.name))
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

const settingsModal = ref({
    open: false,
    initialName: '',
    initialLANEnabled: false,
    initialLANPassword: '',
    LANEnabled: false,
    LANPassword: '',
    saving: false,
    type: 'Modify' as 'Modify' | 'Create',
    error: '',
    project: null as ProjectSummary | null,
})

watch(
    () => [
        settingsModal.value.project?.name,
        settingsModal.value.project?.path,
        settingsModal.value.project?.modelUsed,
        settingsModal.value.project?.port,
        settingsModal.value.LANEnabled,
        settingsModal.value.LANPassword,
    ],
    () => {
        settingsModal.value.error = ''
    },
)

watch(
    () => settingsModal.value.open,
    (open) => {
        if (!open) {
            // allow the SideModal component to fully unmount first (avoid blank modal)
            setTimeout(() => {
                if (settingsModal.value.open) return
                settingsModal.value = {
                    open: false,
                    initialName: '',
                    initialLANEnabled: false,
                    initialLANPassword: '',
                    LANEnabled: false,
                    LANPassword: '',
                    saving: false,
                    type: 'Modify',
                    error: '',
                    project: null,
                }
            }, 200)
        }
    },
)

watch(
    () => settingsModal.value.project?.port,
    (port) => {
        port = Number(port)
        if (Number.isNaN(port)) {
            settingsModal.value.project!.port = 1024
            return
        }
        if (port < 1024) { settingsModal.value.project!.port = 1024 }
        if (port > 49150) { settingsModal.value.project!.port = 49150 }
    },
)

async function toggleStar(projectID: string) {
    const project = projects.value.find(p => p.id === projectID)
    if (!project) return
    if (project) {
        project.star = !project.star
    }
    const result = await ModifyProject(projectID, 'star', project.star)
    if (result.statusCode !== 200) {
        console.error(`Failed to modify project: ${result.message}`)
    }
}

async function openOptions(projectID: string) {
    const project = projects.value.find(p => p.id === projectID)
    if (!project) return

    let LANPassword = ''
    try {
        LANPassword = await GetProjectLANPassword(project.id)
    } catch (error) {
        console.error('Unable to load project LAN password', error)
    }

    settingsModal.value = {
        open: true,
        initialName: project.name,
        initialLANEnabled: project.lanStatus !== '',
        initialLANPassword: LANPassword,
        LANEnabled: project.lanStatus !== '',
        LANPassword,
        saving: false,
        type: 'Modify',
        error: '',
        project: structuredClone(toRaw(project)) as ProjectSummary,
    }
}

async function updateModifiedProjects(cancelled: boolean = false) {
    if (settingsModal.value.saving) return true
    if (cancelled) {
        settingsModal.value.open = false
        return
    }

    if (!settingsModal.value.project) return true;

    const activeModal = settingsModal.value
    activeModal.saving = true
    try {
    const LANPassword = settingsModal.value.LANEnabled ? settingsModal.value.LANPassword : ''
    if (settingsModal.value.LANEnabled && !/^(?=.*[A-Z])(?=.*[a-z])(?=.*\d)(?=.*[^A-Za-z0-9\s])[\x21-\x7E]{8,64}$/.test(LANPassword)) {
        settingsModal.value.error = 'LAN password: use 8-64 characters with uppercase, lowercase, a number, and a symbol.'
        return true
    }

    if (settingsModal.value.type === 'Create') {
        const result = await CreateProject(
            settingsModal.value.project.name,
            settingsModal.value.project.path,
            settingsModal.value.project.modelUsed,
            settingsModal.value.project.port,
            LANPassword
        )

        if (result.statusCode !== 201) {
            settingsModal.value.error = result.message
            return true
        }

        settingsModal.value.open = false
        await refreshProjects(false)
        return

    } else if (settingsModal.value.type === 'Modify') {
        const project = projects.value.find(p => p.id === settingsModal.value.project?.id)

        if (!project || !settingsModal.value.project) { // unlikely but just in case
            settingsModal.value.open = false
            return
        }

        const updatedProject = settingsModal.value.project

        // if the name changed, update first to avoid conflicts
        if (project.name !== updatedProject.name) {
            const result = await ModifyProject(project.id, 'name', updatedProject.name)
            if (result.statusCode !== 200) {
                settingsModal.value.error = result.message
                return true
            }
            project.name = updatedProject.name
        }

        const changes: Array<[string, string | number | boolean]> = [
            ['star', updatedProject.star],
            ['model', updatedProject.modelUsed],
            ['port', updatedProject.port],
        ]
        for (const [attribute, value] of changes) {
            const currentValue = attribute === 'model' ? project.modelUsed : project[attribute as 'star' | 'port']
            if (currentValue !== value) {
                const result = await ModifyProject(project.id, attribute, value)
                if (result.statusCode !== 200) {
                    settingsModal.value.error = result.message
                    return true
                }
            }
        }
        if (settingsModal.value.LANEnabled !== settingsModal.value.initialLANEnabled || LANPassword !== settingsModal.value.initialLANPassword) {
            const result = await ModifyProject(project.id, 'LANPassword', LANPassword)
            if (result.statusCode !== 200) {
                settingsModal.value.error = result.message
                return true
            }
        }
        settingsModal.value.open = false
        await refreshProjects(false)
    }
    } catch (cause) {
        if (settingsModal.value === activeModal) {
            settingsModal.value.error = cause instanceof Error ? cause.message : 'Unable to save project'
        }
        return true
    } finally {
        if (settingsModal.value === activeModal) activeModal.saving = false
    }
}

async function selectProjectDirectory(title: string) {
    if (!settingsModal.value.project) return

    const selectedDirectory = await SelectDirDialog(title)
    if (selectedDirectory) {
        settingsModal.value.project.path = selectedDirectory
    }
}

async function DeleteProject(projectID: string) {
    const project = projects.value.find(item => item.id === projectID)
    if (!project) return
    const result = await DeleteProjectFunc(project.id)
    if (result.statusCode !== 200) {
        settingsModal.value.error = result.message
        return
    }
    settingsModal.value.open = false
    await refreshProjects(false)
}

async function ReindexProject(projectID: string) {
    settingsModal.value.open = false
    const project = projects.value.find(item => item.id === projectID)
    if (project) ReindexProjectFunc(project.id)
    await refreshProjects(false)
}

async function createProjectModal() {
    let project: ProjectSummary = {
        id: '',
        name: '',
        path: '',
        star: false,
        port: await GetAvailablePort(),
        lastModified: new Date().toISOString(),
        modelUsed: '',
        status: 1,
        lanStatus: '',
    }

    settingsModal.value = {
        open: true,
        initialName: project.name,
        initialLANEnabled: false,
        initialLANPassword: '',
        LANEnabled: false,
        LANPassword: '',
        saving: false,
        type: 'Create',
        error: '',
        project,
    }
}

</script>

<template>
    <div id="projects">
        <div id="header">
            <h1>Projects</h1>
            <span id="buttons">
                <button class="create" @click="createProjectModal()">Create</button>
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
                    <td @click="openOptions(project.id)">
                        <img src="../../assets/images/options.svg" alt="options" class="options">
                    </td>
                </tr>
            </tbody>
        </table>
        <p v-if="projects.length === 0" id="no-projects">No projects?<br />Create one!</p>

        <!-- settings modal -->
        <SideModal :open="settingsModal.open" :busy="settingsModal.saving" :close="updateModifiedProjects">
            <h2>{{ settingsModal.type == 'Create' ? 'Create Project' : 'Modify Project' }}</h2>
            <br />
            <div v-if="settingsModal.project" id="project-settings">
                <label for="project-name">Project Name</label>
                <input type="text" id="project-name" v-model="settingsModal.project.name" placeholder="My New Project" maxlength="20"/>
                <p class="error" v-if="settingsModal.error.startsWith('name: ')">{{ settingsModal.error.slice('name: '.length) }}</p>
                <br /><br />

                <label for="project-path">Project Folder</label>
                <div id="project-path">
                    <input type="text" v-model="settingsModal.project.path" readonly placeholder="Select a project folder"/>
                    <button type="button" @click="selectProjectDirectory('Select your project folder')">Browse</button>
                </div>
                <p class="error" v-if="settingsModal.error.startsWith('path: ')">{{ settingsModal.error.slice('path: '.length) }}</p>
                <br />

                <div id="project-model">
                    <label for="project-model">Model</label>
                    <select v-model="settingsModal.project.modelUsed">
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
                            <input type="number" id="project-port" v-model.number="settingsModal.project.port"/>
                        </span>
                        <p class="error" v-if="settingsModal.error.startsWith('port: ')">{{ settingsModal.error.slice('port: '.length) }}</p>
                    </div>
                    <div id="project-lan">
                        <label for="project-lan-enabled">Expose to LAN</label>
                        <input id="project-lan-enabled" type="checkbox" v-model="settingsModal.LANEnabled" />
                        <div v-if="settingsModal.LANEnabled" class="lan-password">
                            <label for="project-lan-password">Password</label>
                            <input id="project-lan-password" type="text" autocomplete="off" v-model="settingsModal.LANPassword" placeholder="Enter a LAN password" maxlength="64" />
                            <p>8–64 characters, including uppercase, lowercase, a number, and a symbol.</p>
                        </div>
                    </div>
                </details>
                <p class="error" v-if="settingsModal.error && !settingsModal.error.startsWith('name: ') && !settingsModal.error.startsWith('path: ') && !settingsModal.error.startsWith('model: ') && !settingsModal.error.startsWith('port: ')">{{ settingsModal.error }}</p>
                <br /><br />
                <span v-if="settingsModal.type === 'Modify'" class="project-actions">
                    <button type="button" id="reindex" @click="ReindexProject(settingsModal.project.id)">Reindex</button>
                    <button type="button" id="delete" @click="DeleteProject(settingsModal.project.id)">Delete</button>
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

#header button {
    margin-left: 0.625rem;
    padding: 0.3125rem 0.625rem;
    font-size: 1rem;
    border: none;
    border-radius: 5px;
    cursor: pointer;
    transition-duration: 0.5s;
}

#header button.create {
    background-color: var(--accent-deep);
    border: 1px solid var(--accent);
    color: white;
}

#project-settings {
    width: 100%;
}

#project-name {
    outline: none;
    border: 1px solid #454545;
    border-radius: 5px;
    padding: 0.3125rem 0.625rem;
    width: 100%;
    margin-top: 0.625rem;
    font-size: 0.8rem;
    color: white;
    background-color: #242424;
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
    margin: 0.3125rem 0 0 0;
}

#project-advanced {
    margin-top: 0.625rem;
    border: 1px solid #454545;
    border-radius: 5px;
    padding: 0.625rem;
}

#project-port label, #project-port p.error {
    margin-left: 1.25rem;
}

#project-port input {
    margin-left: 0.625rem;
    outline: none;
    border: 1px solid #454545;
    border-radius: 5px;
    padding: 0.3125rem 0.625rem;
    width: 3.75rem;
    text-align: center;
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
}

.lan-password input {
    box-sizing: border-box;
    width: 100%;
    padding: 0.375rem 0.5rem;
    border: 1px solid #454545;
    border-radius: 4px;
    background: #242424;
    color: white;
}

.lan-password p {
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