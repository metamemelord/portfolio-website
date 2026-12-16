import { createRouter, createMemoryHistory, createWebHistory } from "vue-router";
import Home from "./components/Home.vue";
import { loadPageData } from "./page-data";

const routes = [
  { path: "/", name: "home", component: Home },
  { path: "/:pathMatch(.*)*", name: "not-found", component: () => import("./components/404.vue") }
];

export function createPortfolioRouter(store, apiOrigin, hydrated) {
  const history = import.meta.env.SSR ? createMemoryHistory() : createWebHistory();
  const router = createRouter({ history, routes });

  const pendingData = new WeakMap();
  router.beforeResolve(async (to, from) => {
    if (!hydrated && (to.name !== from.name || to.path !== from.path)) {
      pendingData.set(to, await loadPageData(to, apiOrigin, store.state.profile));
    }
    hydrated = false;
  });
  router.afterEach((to, from, failure) => {
    if (failure) return;
    store.commit("SET_CONTACT_ME_DIALOG", false);
    const data = pendingData.get(to);
    if (data) {
      store.commit("SET_PAGE_DATA", data);
    }
    if (!import.meta.env.SSR) {
      const siteTitle = (store.state.profile?.name || "Gaurav Saini") + " | Metamemelord";
      document.title = to.name === "not-found" ? "Page not found | " + siteTitle : siteTitle;
    }
  });

  return router;
}
