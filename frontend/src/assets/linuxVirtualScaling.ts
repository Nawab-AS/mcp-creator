import { onBeforeUnmount, onMounted, ref, type Ref } from "vue";
import { System } from "@wailsio/runtime";

export function useLinuxVirtualScaling(appElement: Ref<HTMLElement | null>) {
    const isLinux = ref(System.IsLinux());

    const updateLinuxZoom = () => {
        const element = appElement.value;
        if (!element) return;

        const zoom = Math.min(
            window.innerWidth / element.offsetWidth,
            window.innerHeight / element.offsetHeight,
        );
        element.style.setProperty("--app-zoom", String(zoom));
    };

    const syncLinuxLayout = () => {
        isLinux.value = System.IsLinux();
        if (isLinux.value) {
            requestAnimationFrame(updateLinuxZoom);
        }
    };

    onMounted(() => {
        window.addEventListener("wails:runtime-config-ready", syncLinuxLayout);
        syncLinuxLayout();
        updateLinuxZoom();
        window.addEventListener("resize", updateLinuxZoom);
    });

    onBeforeUnmount(() => {
        window.removeEventListener("wails:runtime-config-ready", syncLinuxLayout);
        window.removeEventListener("resize", updateLinuxZoom);
    });

    return { isLinux };
}