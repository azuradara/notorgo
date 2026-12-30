<script setup lang="ts">
import { computed } from "vue";
import OptionSelect from "@/components/option-select.vue";
import SegmentEvent from "@/components/segments/segment-event.vue";
import SegmentFilter from "@/components/segments/segment-filter.vue";
import SegmentMessage from "@/components/segments/segment-message.vue";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { useAttributes, useObjectTypes, useSegments } from "@/composables/use-names";
import type { EventRow, GroupRow, JourneyScope, MessageRow, Row } from "@/lib/segment";
import { matches, newEvent, newFilter, newGroup, newObject, platforms } from "@/lib/segment";

const props = defineProps<{
  depth?: number;
  scope?: JourneyScope;
  object?: string;
  current?: string;
}>();
const group = defineModel<GroupRow>({ required: true });
const attributes = useAttributes();
const segments = useSegments();
const types = useObjectTypes();

const maxDepth = 3;
const names: Record<Row["kind"], string> = {
  attribute: "Attribute",
  relationship: "Relationship",
  event: "Event",
  message: "Message activity",
  segment: "Segment",
  device: "App on a device",
  object: "Object",
  group: "Group",
};
const newRows: Record<Exclude<Row["kind"], "object">, () => Row> = {
  attribute: () => ({ kind: "attribute", ...newFilter() }),
  relationship: () => ({ kind: "relationship", ...newFilter() }),
  event: () => newEvent(!!props.scope && !props.scope.alwaysSinceStart),
  message: () => ({ kind: "message", did: "opened", type: "", step: "", days: "" }),
  segment: () => ({ kind: "segment", is: "in", name: "" }),
  device: () => ({ kind: "device", is: "has", platform: "any", days: "" }),
  group: () => ({ ...newGroup(), match: "or" }),
};

const type = computed(() => types.value?.find(({ name }) => name === props.object));
const known = computed(() =>
  props.object
    ? ["created_at", ...(type.value?.attributes ?? [])]
    : ["email", "phone", "locale", "created_at", ...(attributes.value ?? [])],
);
const choices = computed(() => {
  const choicesOf = (kinds: (keyof typeof newRows)[]) =>
    kinds.map((kind) => ({ label: names[kind], create: newRows[kind] }));
  const groups = (props.depth ?? 0) < maxDepth ? choicesOf(["group"]) : [];
  if (props.object) {
    return [...choicesOf(["attribute", "relationship", "event"]), ...groups];
  }

  const own = props.current ?? props.scope?.object;
  return [
    ...choicesOf(["attribute", "event", "message", "segment", "device"]),
    ...(own ? [{ label: `This ${own}`, create: () => newObject(own, true) }] : []),
    ...(types.value ?? []).map(({ name, label }) => ({ label, create: () => newObject(name) })),
    ...groups,
  ];
});

const labelOf = (name: string) => types.value?.find((t) => t.name === name)?.label ?? name;
</script>

<template>
  <div class="grid gap-3 justify-items-start min-w-0">
    <OptionSelect
      v-if="group.rows.length > 1 || group.match !== 'and' || depth"
      v-model="group.match"
      label="Match"
      :options="matches"
    />
    <ul v-if="group.rows.length" class="w-full">
      <li v-for="(row, i) in group.rows" :key="i">
        <span
          v-if="i"
          class="ml-5 flex h-8 items-center border-l pl-3 text-[13px] text-muted-foreground"
          >{{ group.match.endsWith("or") ? "or" : "and" }}</span
        >
        <div
          class="relative grid grid-cols-1 gap-2 rounded-md border py-2"
          :class="row.kind === 'group' ? 'bg-muted/50 px-2' : 'bg-background pr-12 pl-3'"
        >
          <SegmentGroup
            v-if="row.kind === 'group'"
            v-model="group.rows[i] as GroupRow"
            :depth="(depth ?? 0) + 1"
            :scope="scope"
            :object="object"
            :current="current"
          />
          <div
            v-else-if="row.kind === 'attribute' || row.kind === 'relationship'"
            class="flex flex-wrap items-center gap-2"
          >
            <span v-if="row.kind === 'relationship'">Relationship</span>
            <SegmentFilter
              v-model="group.rows[i] as typeof row"
              label="Attribute"
              :options="row.kind === 'relationship' ? type?.relationship_attributes : known"
            />
          </div>
          <div v-else-if="row.kind === 'object'" class="grid min-w-0 gap-3">
            <div v-if="row.current" class="flex flex-wrap items-center gap-2">
              <OptionSelect
                v-model="row.is"
                :label="`This ${row.type}`"
                :options="{
                  has: `This ${row.type} matches`,
                  'has not': `This ${row.type} does not match`,
                }"
              />
            </div>
            <div v-else class="flex flex-wrap items-center gap-2">
              <OptionSelect
                v-model="row.is"
                :label="labelOf(row.type)"
                :options="{ has: 'Has', 'has not': 'Does not have' }"
              />
              <label class="flex items-center gap-2 whitespace-nowrap"
                >at least<Input v-model="row.atLeast" type="number" min="1" class="w-18" required
              /></label>
              <label class="flex items-center gap-2 whitespace-nowrap"
                >at most<Input
                  v-model="row.atMost"
                  type="number"
                  min="1"
                  placeholder="Any"
                  class="w-18"
              /></label>
              <span>{{ labelOf(row.type) }} where</span>
            </div>
            <SegmentGroup v-model="row.group" :depth="1" :scope="scope" :object="row.type" />
          </div>
          <div v-else-if="row.kind === 'segment'" class="flex flex-wrap items-center gap-2">
            <OptionSelect
              v-model="row.is"
              label="Segment membership"
              :options="{ in: 'In segment', 'not in': 'Not in segment' }"
            />
            <OptionSelect
              v-model="row.name"
              label="Segment"
              :placeholder="segments?.length ? 'Choose' : 'No segments'"
              :options="segments ?? []"
              handles
            />
          </div>
          <SegmentMessage
            v-else-if="row.kind === 'message'"
            v-model="group.rows[i] as MessageRow"
            :scope="scope"
          />
          <div v-else-if="row.kind === 'device'" class="flex flex-wrap items-center gap-2">
            <OptionSelect
              v-model="row.is"
              label="App"
              :options="{ has: 'Has the app on', 'has not': 'Does not have the app on' }"
            />
            <OptionSelect v-model="row.platform" label="Platform" :options="platforms" />
            <label class="flex items-center gap-2 whitespace-nowrap"
              >opened in the last<Input
                v-model="row.days"
                type="number"
                min="1"
                max="3650"
                placeholder="All"
                class="w-20"
              />days</label
            >
          </div>
          <SegmentEvent v-else v-model="group.rows[i] as EventRow" :scope="scope" />
          <Button
            type="button"
            variant="ghost"
            size="icon"
            class="absolute top-2 right-2"
            :aria-label="`Remove ${names[row.kind].toLowerCase()}`"
            @click="group.rows.splice(i, 1)"
            ><span class="i-lucide-x size-4" aria-hidden="true"
          /></Button>
        </div>
      </li>
    </ul>
    <DropdownMenu>
      <DropdownMenuTrigger as-child>
        <Button type="button" variant="outline" size="sm">Add condition</Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start">
        <DropdownMenuItem
          v-for="(choice, i) in choices"
          :key="i"
          @select="group.rows.push(choice.create())"
          >{{ choice.label }}</DropdownMenuItem
        >
      </DropdownMenuContent>
    </DropdownMenu>
  </div>
</template>
