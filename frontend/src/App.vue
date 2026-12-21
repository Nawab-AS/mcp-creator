<script lang="ts" setup>
import { onBeforeUnmount, onMounted, ref } from "vue";
import { System } from "@wailsio/runtime";
// import Initials from "./components/Initials.vue";
import Home from "./components/pseudo-pages/Home.vue";
import Settings from "./components/pseudo-pages/Settings.vue";
import Projects from "./components/pseudo-pages/Projects.vue";
import Models from "./components/pseudo-pages/Models.vue";
import Prebuilt from "./components/pseudo-pages/Prebuilt.vue";
import ProgressUpdates from "./components/ProgressUpdates.vue";
import ExitWarning from "./components/exitWarning.vue";

const pages = {
    "home": Home,
    "projects": Projects,
    "models": Models,
    // "prebuilt": Prebuilt // TODO
}

// const name = ref("Hi S") // Initials: HS
const page = ref("home")
const isLinux = ref(System.IsLinux())
const appElement = ref<HTMLElement | null>(null)

const updateLinuxZoom = () => {
    if (!appElement.value) return

    const zoom = Math.min(
        window.innerWidth / appElement.value.offsetWidth,
        window.innerHeight / appElement.value.offsetHeight,
    )
    appElement.value.style.setProperty("--app-zoom", String(zoom))
}

const syncLinuxLayout = () => {
    isLinux.value = System.IsLinux()
    if (isLinux.value) {
        requestAnimationFrame(updateLinuxZoom)
    }
}

onMounted(() => {
    window.addEventListener("wails:runtime-config-ready", syncLinuxLayout)
    syncLinuxLayout()
    updateLinuxZoom()
    window.addEventListener("resize", updateLinuxZoom)
})

onBeforeUnmount(() => {
    window.removeEventListener("wails:runtime-config-ready", syncLinuxLayout)
    window.removeEventListener("resize", updateLinuxZoom)
})
</script>

<template>
    <div id="app" ref="appElement" :class="{ 'linux-layout': isLinux }">
        <div id="modals"></div>
        <div id="sidebar">
            <div id="greeting">
                <!-- <Initials :Initials="name.split(' ').map(s => s[0]).join('')" /> -->
                <h3>MCP-Creator</h3>
                <img src="./assets/images/settings.svg" alt="settings button" @click="page = 'settings'">
            </div>
            <hr>
            <div id="data">
                <ul id="menu">
                    <li v-for="(_, itemName) in pages" :key="itemName" @click="page = itemName"
                        :class="{ active: page === itemName }">
                        <p>{{ itemName.charAt(0).toUpperCase() + itemName.slice(1) }}</p>
                    </li>
                </ul>
                <ProgressUpdates />
                <ExitWarning />
            </div>
        </div>
        <div id="content">
            <Home v-if="page === 'home'" />
            <Projects v-if="page === 'projects'" />
            <Models v-if="page === 'models'" />
            <Prebuilt v-if="page === 'prebuilt'" />
            <Settings v-if="page === 'settings'" />
        </div>
    </div>
</template>

<style scoped>
#modals {
    display: contents;
}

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
