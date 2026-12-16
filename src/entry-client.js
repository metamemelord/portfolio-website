import { nextTick } from "vue";
import { createPortfolio } from "./main";
import { loadPageData } from "./page-data";

const container = document.getElementById("app");
const loader = document.getElementById("startup-loader");
let initialState;
let portfolio;

try {
  const stateElement = document.getElementById("app-state");
  if (stateElement?.textContent) {
    try {
      initialState = JSON.parse(stateElement.textContent);
    } catch {
      initialState = undefined;
    }
  }
  portfolio = createPortfolio({ initialState });
  const { app, router } = portfolio;
  await router.isReady();
  app.mount(container);
  await nextTick();

  const portrait = container.querySelector(".main__intro-image");
  if (portrait?.decode) {
    let timer;
    await Promise.race([
      portrait.decode().catch(() => {}),
      new Promise(resolve => { timer = setTimeout(resolve, 1000); })
    ]);
    clearTimeout(timer);
  }
} finally {
  loader?.remove();
}

if (initialState && !initialState.pageDataComplete) {
  const { router, store } = portfolio;
  const route = router.currentRoute.value;
  let page = store.state.pageData;
  const stillCurrent = () => router.currentRoute.value.path === route.path && store.state.pageData === page;
  for (const delay of [0, 1000, 3000]) {
    if (delay) await new Promise(resolve => setTimeout(resolve, delay));
    if (!stillCurrent()) break;
    const data = await loadPageData(route, "", store.state.profile, page);
    if (!stillCurrent()) break;
    store.commit("SET_PAGE_DATA", data);
    if (data.complete) break;
    page = store.state.pageData;
  }
}
