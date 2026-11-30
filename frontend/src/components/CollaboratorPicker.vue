<script setup lang="ts">
import { Check } from "@lucide/vue"

import type { Profile } from "@/lib/api"
import { cn } from "@/lib/utils"

defineProps<{ available: Profile[] }>()
const selected = defineModel<number[]>({ required: true })

function toggle(id: number): void {
    selected.value = selected.value.includes(id)
        ? selected.value.filter((x) => x !== id)
        : [...selected.value, id]
}
</script>

<template>
    <div class="flex flex-wrap gap-2" role="group" aria-label="Colaboradores">
        <button
            v-for="p in available"
            :key="p.id"
            type="button"
            :aria-pressed="selected.includes(p.id)"
            :class="
                cn(
                    'inline-flex h-9 max-w-full cursor-pointer items-center gap-2 rounded-md border-2 px-3 text-sm font-medium transition-colors outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50',
                    selected.includes(p.id)
                        ? 'border-primary bg-primary/10'
                        : 'border-border/50 bg-card text-muted-foreground hover:border-primary/30',
                )
            "
            @click="toggle(p.id)"
        >
            <span
                class="size-2.5 shrink-0 rounded-full"
                :style="{ background: p.color }"
            ></span>
            <span class="truncate">{{ p.name }}</span>
            <Check v-if="selected.includes(p.id)" class="size-4 shrink-0" />
        </button>
    </div>
</template>
