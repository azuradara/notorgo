<script setup lang="ts">
import { useQueryClient } from "@tanstack/vue-query";
import { ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import AppNav from "@/components/layout/app-nav.vue";
import ChangePassword from "@/components/layout/change-password.vue";
import CommandPalette from "@/components/layout/command-palette.vue";
import OrganizationName from "@/components/layout/organization-name.vue";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Sheet, SheetContent, SheetTitle } from "@/components/ui/sheet";
import { useAction } from "@/composables/use-action";
import { useSession } from "@/composables/use-session";
import { api } from "@/lib/api";

const { user } = useSession();
const route = useRoute();
const router = useRouter();
const client = useQueryClient();
const isMenuOpen = ref(false);
const isSearching = ref(false);
const isChangingPassword = ref(false);
const searchKey = navigator.platform.startsWith("Mac") ? "⌘K" : "Ctrl K";

const { mutate: logout } = useAction(
  () => api("DELETE", "/session"),
  async () => {
    user.value = null;
    await router.push("/login");
    client.clear();
  },
);

watch(
  () => route.path,
  () => (isMenuOpen.value = false),
);
</script>

<template>
  <div class="min-h-dvh md:grid md:grid-cols-[232px_minmax(0,1fr)]">
    <header
      class="sticky top-0 z-20 flex h-13 items-center gap-1 border-b bg-canvas px-2 md:hidden"
    >
      <Button variant="ghost" size="icon" aria-label="Menu" @click="isMenuOpen = true"
        ><span class="i-lucide-menu size-5" aria-hidden="true"
      /></Button>
      <OrganizationName />
      <Button
        variant="ghost"
        size="icon"
        aria-label="Search"
        class="ml-auto"
        @click="isSearching = true"
        ><span class="i-lucide-search size-4" aria-hidden="true"
      /></Button>
    </header>
    <aside class="sticky top-0 hidden h-dvh flex-col gap-4 border-r bg-canvas p-3 md:flex">
      <OrganizationName class="px-2 pt-1.5" />
      <button
        type="button"
        class="flex h-8 items-center gap-2.5 rounded-md border bg-background px-2 text-muted-foreground outline-none transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
        @click="isSearching = true"
      >
        <span class="i-lucide-search size-4" aria-hidden="true" />Search
        <kbd class="ml-auto font-sans text-xs">{{ searchKey }}</kbd>
      </button>
      <AppNav />
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" class="justify-start px-2! font-normal">
            <span class="truncate">{{ user?.email }}</span>
            <span
              class="i-lucide-chevrons-up-down ml-auto size-4 text-muted-foreground"
              aria-hidden="true"
            />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" class="w-51">
          <DropdownMenuItem @select="isChangingPassword = true"> Change password </DropdownMenuItem>
          <DropdownMenuItem @select="logout()"> Log out </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </aside>
    <main class="min-w-0 p-4 md:px-8 md:py-6">
      <div class="mx-auto max-w-360 has-[[data-wide]]:max-w-none"><RouterView /></div>
    </main>
    <Sheet v-model:open="isMenuOpen">
      <SheetContent side="left" class="w-72 gap-4 bg-canvas p-3" :aria-describedby="undefined">
        <SheetTitle class="px-2 pt-1 pr-8 text-sm"><OrganizationName /></SheetTitle>
        <AppNav />
        <div class="grid justify-items-start border-t pt-2">
          <span class="max-w-full truncate px-2 py-1 text-muted-foreground">{{ user?.email }}</span>
          <Button variant="ghost" class="px-2" @click="isChangingPassword = true"
            >Change password</Button
          >
          <Button variant="ghost" class="px-2" @click="logout()">Log out</Button>
        </div>
      </SheetContent>
    </Sheet>
    <CommandPalette v-model:open="isSearching" />
    <ChangePassword v-model:open="isChangingPassword" />
  </div>
</template>
