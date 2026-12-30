<script setup lang="ts">
import { ref } from "vue";
import BucketDialog from "@/components/settings/bucket-dialog.vue";
import SettingsCard from "@/components/settings/settings-card.vue";
import { Button } from "@/components/ui/button";
import type { Bucket } from "@/lib/api";

defineProps<{ bucket: Bucket }>();
const editing = ref(false);
</script>

<template>
  <SettingsCard
    icon="i-lucide-image"
    :title="bucket.name || 'No bucket'"
    :text="bucket.name && (bucket.endpoint || `Amazon S3, ${bucket.region}`)"
  >
    <template #actions>
      <Button type="button" variant="outline" size="sm" @click="editing = true">{{
        bucket.name ? "Edit" : "Connect"
      }}</Button>
    </template>
    <dl v-if="bucket.public_url" class="grid gap-1">
      <dt class="text-[13px] text-muted-foreground">CDN URL</dt>
      <dd class="break-all">{{ bucket.public_url }}</dd>
    </dl>
    <BucketDialog v-model:open="editing" :bucket="bucket" />
  </SettingsCard>
</template>
