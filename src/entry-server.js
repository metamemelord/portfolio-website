import { renderToString } from "vue/server-renderer";
import { createPortfolio } from "./main";

export async function render(url, apiOrigin) {
  const { app, store, router } = createPortfolio({ apiOrigin });
  await router.push(url);
  await router.isReady();
  const route = router.currentRoute.value;
  const missing = route.name === "not-found";
  const profile = store.state.profile;
  const siteTitle = (profile?.name || "Gaurav Saini") + " | Metamemelord";
  const title = missing ? "Page not found | " + siteTitle : siteTitle;
  const description = profile?.tagline || profile?.dynamic_content?.tagline ||
    "Gaurav Saini: Distributed systems engineer with experience building and scaling databases, cloud, and reliability infrastructure. Experienced in database internals, performance optimization, fault-tolerant systems, and cross-team technical leadership.";
  return {
    html: await renderToString(app),
    state: store.state,
    status: missing ? 404 : 200,
    title,
    description,
    portraitUrl: store.getters.portraitUrl
  };
}
