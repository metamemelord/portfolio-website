import { createStore } from "vuex";
import portrait from "../assets/Portrait.webp";

export function createPortfolioStore() {
  return createStore({
    state: () => ({
      day: 7,
      evening: 17,
      night: 20,
      contactMeDialog: false,
      profile: null,
      pageData: {},
      pageDataComplete: false,
      renderedAt: Date.now()
    }),
    actions: {
      setContactMeDialog({ commit }, open) {
        commit("SET_CONTACT_ME_DIALOG", open);
      }
    },
    mutations: {
      SET_CONTACT_ME_DIALOG(state, open) {
        state.contactMeDialog = open;
      },
      SET_PAGE_DATA(state, data) {
        state.profile = data.profile;
        state.pageData = data.page;
        state.pageDataComplete = data.complete;
      }
    },
    getters: {
      contactMeDialog: state => state.contactMeDialog,
      profile: state => state.profile,
      portraitUrl: state => state.profile?.dynamic_content?.portrait_url || portrait
    }
  });
}
