<script lang="ts" setup>
import { ref, type Component } from "vue";
import { useLinuxVirtualScaling } from "./assets/linuxVirtualScaling";
import type { SyncedSettings, ProgressUpdate } from "./pages/SyncedSettings.ts";
import { ProgressUpdates, ExitWarning, Initials } from "./components";

import Home from "./pages/Home.vue";
import Projects from "./pages/Projects.vue";
import Models from "./pages/Models.vue";
// import Prebuilt from "./pages/Prebuilt.vue";
import Settings from "./pages/Settings.vue";



const pages = {
    "settings": Settings,
    "home": Home,
    "projects": Projects,
    "models": Models,
    // "prebuilt": Prebuilt // TODO
} satisfies Record<string, Component> // sets key as an 'enum' for `pages`

// const name = ref("Hi S") // Initials: HS
const page = ref<keyof typeof pages>("home")

const syncedSettings = ref<SyncedSettings>({
    modelsList: [],
    projectsList: [],
    updates: new Map<string, ProgressUpdate>(),
})

// linux virtual scaling
const appElement = ref<HTMLElement | null>(null)
const { isLinux } = useLinuxVirtualScaling(appElement)
</script>

<template>
    <div id="app" ref="appElement" :class="{ 'linux-layout': isLinux }">
        <div id="sidebar">
            <div id="greeting">
                <!-- <Initials :Initials="name.split(' ').map(s => s[0]).join('')" /> -->
                <h3>MCP-Creator</h3>
                <img src="./assets/images/settings.svg" alt="settings button" @click="page = 'settings'">
            </div>
            <hr>
            <div id="data">
                <ul id="menu">
                    <template v-for="(_, itemName) in pages" :key="itemName">
                        <li v-if="itemName !== 'settings'" @click="page = itemName"
                            :class="{ active: page === itemName }">
                            <p>{{ itemName.charAt(0).toUpperCase() + itemName.slice(1) }}</p>
                        </li>
                    </template>
                </ul>
                <ProgressUpdates v-model:synced-settings="syncedSettings" />
                <ExitWarning />
            </div>
        </div>
        <div id="content">
            <component :is="pages[page]" v-model:synced-settings="syncedSettings" />
        </div>
    </div>
</template>

<style scoped>
#sidebar {
    box-sizing: border-box;
    position: relative;
    z-index: 1;
    height: 100%;
    width: 12.5rem;
    min-width: 12.5rem;
    flex: 0 0 12.5rem;

    background-color: var(--surface);
    border-right: 1px solid var(--border);
}

#greeting {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.9375rem 0.625rem;
}

#greeting>img {
    width: 1.875rem;
    height: 1.875rem;
    transition: all 0.2s ease-in-out;
    transition-delay: 0.1s;
    scale: 1.25;
}

#greeting>img:hover {
    cursor: pointer;
    filter: brightness(1.1);
    scale: 1.35;
}

#greeting>h3 {
    margin: 0;
    font-size: 1.2rem;
    font-weight: 600;
}

hr {
    border: 0;
    height: 2px;
    background-color: var(--border);
    margin: 0;
}

#data {
    display: flex;
    flex-direction: column;
    height: calc(100% - 4.375rem);
    min-height: 0;
}

#menu {
    list-style: none;
    flex: 0 0 auto;
    padding: 0;
    margin: 0;
    gap: 0.625rem;
}

#menu>li {
    margin: 0.625rem 0.625rem;
    transition: all 0.3s ease-in-out;
    text-align: center;
    border-radius: var(--radius-control);
    height: 2.25rem;
    display: flex;
    align-items: center;
    justify-content: center;
}

#menu>li:hover {
    cursor: pointer;
    background-color: var(--surface-hover);
}

#menu>li.active {
    background-color: #353535;
}

#content {
    flex: 1;
    min-width: 0;
    padding: 0;
}

#content>div {
    min-width: 0;
    height: 100%;
    overflow: auto;
    overflow-x: hidden;
    box-sizing: border-box;
    background-color: var(--app-bg);
}
</style>