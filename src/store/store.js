import Vue from "vue";
import Vuex from "vuex";

import blogPosts from "./modules/posts";

Vue.use(Vuex);

export default new Vuex.Store({
  state: {
    day: 7,
    evening: 17,
    night: 20,
    contactMeDialog: false,
    profile: null,
  },
  actions: {
    setContactMeDialog: ({ commit }, contactMeDialog) => {
      commit("SET_CONTACT_ME_DIALOG", contactMeDialog);
    },
    loadProfile: ({ commit }) => {
      return Vue.http.get("/api/profile").then(
        response => commit("SET_PROFILE", response.body || {}),
        () => commit("SET_PROFILE", {})
      );
    },
  },
  mutations: {
    SET_CONTACT_ME_DIALOG(state, contactMeDialog) {
      state.contactMeDialog = contactMeDialog;
    },
    SET_PROFILE(state, profile) {
      state.profile = profile;
    }
  },
  getters: {
    contactMeDialog: state => {
      return state.contactMeDialog;
    },
    profile: state => {
      return state.profile;
    }
  },
  modules: {
    blogPosts
  }
});
