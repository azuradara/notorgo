<script setup lang="ts">
import RowLink from "@/components/row-link.vue";
import TimeAgo from "@/components/time-ago.vue";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import type { Contact } from "@/lib/api";
import { contactLink, contactName } from "@/lib/format";

defineProps<{ contacts: Contact[] }>();
defineSlots<{ actions?: (props: { contact: Contact }) => unknown }>();
</script>

<template>
  <Table class="table-fixed">
    <TableHeader>
      <TableRow>
        <TableHead>Email</TableHead>
        <TableHead class="hidden sm:table-cell">Name</TableHead>
        <TableHead class="hidden w-84 2xl:table-cell">ID</TableHead>
        <TableHead class="hidden w-38 lg:table-cell">Phone</TableHead>
        <TableHead class="hidden w-20 lg:table-cell">Locale</TableHead>
        <TableHead class="w-28 text-right">Created</TableHead>
        <TableHead v-if="$slots.actions" class="w-12"
          ><span class="sr-only">Actions</span></TableHead
        >
      </TableRow>
    </TableHeader>
    <TableBody>
      <TableRow
        v-for="contact in contacts"
        :key="contact.id"
        class="cursor-pointer"
        @click="$router.push(contactLink(contact.id))"
      >
        <TableCell class="truncate">
          <RowLink
            :to="contactLink(contact.id)"
            :class="contact.email ? '' : 'text-muted-foreground'"
            >{{ contact.email ?? "No email" }}</RowLink
          >
        </TableCell>
        <TableCell class="hidden truncate sm:table-cell"
          ><bdi>{{ contactName(contact.attributes) }}</bdi></TableCell
        >
        <TableCell class="hidden truncate font-mono text-muted-foreground 2xl:table-cell">{{
          contact.id
        }}</TableCell>
        <TableCell class="hidden tabular-nums text-muted-foreground lg:table-cell">{{
          contact.phone
        }}</TableCell>
        <TableCell class="hidden text-muted-foreground lg:table-cell">{{
          contact.locale
        }}</TableCell>
        <TableCell class="text-right"><TimeAgo :at="contact.created_at" /></TableCell>
        <TableCell v-if="$slots.actions" class="text-right" @click.stop
          ><slot name="actions" :contact="contact"
        /></TableCell>
      </TableRow>
    </TableBody>
  </Table>
</template>
