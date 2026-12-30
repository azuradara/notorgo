<script setup lang="ts">
import CodeExample from "@/components/code-example.vue";
import CodeText from "@/components/reference/code-text.vue";
import { useSession } from "@/composables/use-session";

const { isAdmin } = useSession();
const base = location.origin;
const section =
  "grid scroll-mt-28 gap-x-10 gap-y-5 border-t py-8 first-of-type:border-t-0 first-of-type:pt-0 md:scroll-mt-14 lg:scroll-mt-0 xl:grid-cols-2";

const keyRequest = `curl ${base}/v1/contacts \\
  -H "Authorization: Bearer $KEY"`;
const pageRequest = `curl "${base}/v1/contacts?limit=100&after=usr_1042" \\
  -H "Authorization: Bearer $KEY"`;
const idempotentRequest = `curl -X POST ${base}/v1/messages \\
  -H "Authorization: Bearer $KEY" \\
  -H "Idempotency-Key: order-1042-shipped" \\
  -H "Content-Type: application/json" \\
  -d '{ "to": "ada@example.com", "template": "order_shipped" }'`;

const errors = {
  400: "The body is not valid JSON.",
  401: "The key is missing or wrong.",
  403: "The key does not have the scope of the endpoint.",
  404: "The item was not found.",
  409: "The item is in a state that does not allow this request.",
  413: "The body is too large.",
  422: "A field is missing or has an invalid value.",
  500: "The request failed on the server.",
};
const errorResponse = JSON.stringify(
  {
    title: "Unprocessable Entity",
    status: 422,
    detail: "validation failed",
    errors: [
      { message: "expected required property name to be present", location: "body", value: {} },
    ],
  },
  null,
  2,
);
</script>

<template>
  <section id="requests" :class="section">
    <div class="grid min-w-0 content-start gap-3">
      <h3 class="text-base font-semibold">Requests</h3>
      <p>
        <CodeText :text="`The base URL is \`${base}/v1\`.`" /> Requests and responses are JSON, and
        times are in ISO 8601 with a timezone.
      </p>
      <p>
        This reference is also available as an
        <a href="/openapi.json" class="underline underline-offset-3">OpenAPI file</a>.
      </p>
    </div>
  </section>
  <section id="authentication" :class="section">
    <div class="grid min-w-0 content-start gap-3">
      <h3 class="text-base font-semibold">Authentication</h3>
      <p><CodeText text="Send an API key in the `Authorization` header of each request." /></p>
      <p v-if="isAdmin">
        Create a key in the
        <RouterLink to="/settings/keys" class="underline underline-offset-3">settings</RouterLink>.
      </p>
      <p v-else>An admin can create a key in the settings.</p>
      <p>
        <CodeText
          text="A key has one or more of the scopes `read`, `write` and `send`. The scope that you need is listed with each endpoint."
        />
      </p>
    </div>
    <CodeExample class="self-start" :code="keyRequest" />
  </section>
  <section id="errors" :class="section">
    <div class="min-w-0">
      <h3 class="text-base font-semibold">Errors</h3>
      <p class="mt-3">
        <CodeText
          text="The reason is in `detail`. When fields are refused, each one is listed in `errors`."
        />
      </p>
      <dl class="mt-4 divide-y border-t text-[13px]">
        <div v-for="(text, status) in errors" :key="status" class="flex gap-4 py-2.5">
          <dt class="font-mono">{{ status }}</dt>
          <dd class="text-muted-foreground">{{ text }}</dd>
        </div>
      </dl>
    </div>
    <CodeExample class="self-start" title="Response 422" :code="errorResponse" lang="json" />
  </section>
  <section id="lists" :class="section">
    <div class="grid min-w-0 content-start gap-3">
      <h3 class="text-base font-semibold">Lists</h3>
      <p>
        <CodeText
          text="A page has 50 items by default and up to 100 with `limit`. When `has_more` is true, send the ID of the last item as `after` to get the next page."
        />
      </p>
    </div>
    <CodeExample class="self-start" :code="pageRequest" />
  </section>
  <section id="retries" :class="section">
    <div class="grid min-w-0 content-start gap-3">
      <h3 class="text-base font-semibold">Retries</h3>
      <p>
        <CodeText
          text="Send an `Idempotency-Key` with a message to send it once, even when the request is repeated. You get the first message again for the same request, and a `409` for a different request with the same key."
        />
      </p>
      <p>
        <CodeText text="An event with an `id` that was received in the last 30 days is ignored." />
      </p>
    </div>
    <CodeExample class="self-start" :code="idempotentRequest" />
  </section>
</template>
