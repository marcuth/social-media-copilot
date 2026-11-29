import { Events } from "@wailsio/runtime"
import { ref } from "vue"

import { refreshProfiles } from "./store"
import { toastError } from "./toast"
import { DataChanged } from "./api"

/** Bumped when another process (the MCP server) changes the data. */
export const dataRevision = ref(0)

export function watchExternalChanges(): () => void {
    return Events.On(DataChanged, async () => {
        try {
            await refreshProfiles()
        } catch (e) {
            toastError(e)
        }
        dataRevision.value++
    })
}
