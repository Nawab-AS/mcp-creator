<script setup lang="ts">
import { OpenStorageDir, Uninstall } from '../../../bindings/mcp-creator/backend/backend'

</script>


<template>
    <div id="settings">
        <h1 id="header">Settings</h1>

        <div id="buttons">
            <button class="destructive" @click="Uninstall()">Uninstall</button>
            <button class="secondary" @click="OpenStorageDir()">Open Storage Directory</button>
        </div>
    </div>
</template>

<style scoped>
#settings {
    min-height: 100%;
    padding: 1.25rem 1rem;
}

h1 {
    margin: 0;
    margin-bottom: 1.5rem;
    color: #f3f6fb;
    font-size: 2rem;
}

#buttons {
    display: flex;
    flex-direction: column;
    gap: 0.625rem;
    margin-top: 1.875rem;
}

#buttons button {
    width: fit-content;
    padding: 0.4375rem 0.6875rem;
    font: inherit;
    font-size: 0.85rem;
    font-weight: 600;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-control);
    cursor: pointer;
}

#buttons button.destructive {
    background-color: var(--danger);
    border-color: var(--danger-border);
    color: #fff;
}

#buttons button.secondary {
    background-color: #3c3c3c;
    color: var(--text-primary);
}
</style>