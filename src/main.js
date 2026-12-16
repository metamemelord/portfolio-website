import { createSSRApp } from "vue";
import App from "./App.vue";
import { createPortfolioRouter } from "./routes";
import { createPortfolioStore } from "./store/store";
import "normalize.css";

const focusObservers = new WeakMap();

export function createPortfolio({ apiOrigin = "", initialState } = {}) {
  const store = createPortfolioStore();
  if (initialState) store.replaceState(initialState);

  const router = createPortfolioRouter(store, apiOrigin, Boolean(initialState));
  const app = createSSRApp(App);

  app.directive("infocus", {
    mounted(element, { value }) {
      const classes = String(value || "").split(/\s+/).filter(Boolean);
      if (!classes.length) return;
      if (typeof IntersectionObserver === "undefined") {
        element.classList.add(...classes);
        return;
      }
      const observer = new IntersectionObserver(
        entries => {
          if (entries.some(entry => entry.isIntersecting)) {
            element.classList.add(...classes);
            observer.disconnect();
            focusObservers.delete(element);
          }
        },
        { threshold: 0.25 }
      );
      focusObservers.set(element, observer);
      observer.observe(element);
    },
    unmounted(element) {
      focusObservers.get(element)?.disconnect();
      focusObservers.delete(element);
    }
  });

  app.use(store);
  app.use(router);
  return { app, store, router };
}
