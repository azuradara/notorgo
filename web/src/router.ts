import { createRouter, createWebHistory } from "vue-router";
import { useSession } from "@/composables/use-session";
import { channelKeys } from "@/lib/channels";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/login", component: () => import("@/pages/login-page.vue"), meta: { guest: true } },
    {
      path: "/forgot-password",
      component: () => import("@/pages/forgot-page.vue"),
      meta: { guest: true },
    },
    {
      path: "/password",
      component: () => import("@/pages/password-page.vue"),
      meta: { guest: true },
    },
    {
      path: "/",
      component: () => import("@/components/layout/app-layout.vue"),
      children: [
        { path: "", component: () => import("@/pages/overview-page.vue") },
        { path: "messages/:id?", component: () => import("@/pages/messages-page.vue") },
        { path: "broadcasts/:id?", component: () => import("@/pages/broadcasts-page.vue") },
        { path: "journeys/:id?", component: () => import("@/pages/journeys-page.vue") },
        {
          path: "journeys/:id/contacts/:run?",
          component: () => import("@/pages/journey-contacts-page.vue"),
        },
        { path: "contacts/:id?", component: () => import("@/pages/contacts-page.vue") },
        {
          path: "objects/:type/:id?",
          component: () => import("@/pages/objects-page.vue"),
        },
        { path: "imports/:id?", component: () => import("@/pages/imports-page.vue") },
        { path: "events", component: () => import("@/pages/events-page.vue") },
        { path: "events/all", component: () => import("@/pages/event-log-page.vue") },
        { path: "segments/:name?", component: () => import("@/pages/segments-page.vue") },
        {
          path: "templates",
          redirect: "/templates/email",
          children: [
            { path: "email/:name?", component: () => import("@/pages/templates-page.vue") },
            {
              path: "whatsapp/:name?",
              component: () => import("@/pages/whatsapp-templates-page.vue"),
            },
            { path: "push/:name?", component: () => import("@/pages/push-templates-page.vue") },
            { path: ":name", redirect: (to) => `/templates/email/${String(to.params.name)}` },
          ],
        },
        { path: "stats", redirect: "/" },
        { path: "docs", redirect: "/reference" },
        { path: "blocked", component: () => import("@/pages/blocked-page.vue") },
        { path: "topics", component: () => import("@/pages/topics-page.vue") },
        { path: "reference/:section?", component: () => import("@/pages/reference-page.vue") },
        { path: "users", redirect: "/settings/users" },
        { path: "keys", redirect: "/settings/keys" },
        {
          path: "settings",
          component: () => import("@/components/settings/settings-layout.vue"),
          redirect: "/settings/general",
          meta: { admin: true },
          children: [
            { path: "users", component: () => import("@/pages/users-page.vue") },
            { path: "objects", component: () => import("@/pages/object-types-page.vue") },
            { path: "keys", component: () => import("@/pages/keys-page.vue") },
            { path: "sending", redirect: "/settings/email" },
            {
              path: `:tab(general|branding|${channelKeys.join("|")})`,
              component: () => import("@/pages/settings-page.vue"),
            },
          ],
        },
      ],
    },
    { path: "/:rest(.*)*", redirect: "/" },
  ],
});

router.beforeEach(async (to) => {
  if (to.path === "/password") {
    return true;
  }

  const user = await useSession().load();
  if (!user) {
    const next = to.path === "/" ? {} : { next: to.fullPath };
    return to.meta.guest ? true : { path: "/login", query: next };
  }

  const isForbidden = to.meta.admin && user.role !== "admin";
  return to.meta.guest || isForbidden ? "/" : true;
});
