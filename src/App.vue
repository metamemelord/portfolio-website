<template>
  <div class="portfolio">
    <app-header />
    <transition name="fade" mode="out-in">
      <div v-if="contactMeDialog" class="page-shield"></div>
    </transition>
    <router-view v-slot="{ Component, route }">
      <transition name="fade" mode="out-in">
        <keep-alive include="Home">
          <component :is="Component" :key="route.path" />
        </keep-alive>
      </transition>
    </router-view>
    <contact-me />
    <app-footer />
  </div>
</template>

<script>
import Header from "./components/Header.vue";
import Footer from "./components/Footer.vue";
import contactMe from "./components/ContactMe.vue";

export default {
  name: "app",
  components: {
    appHeader: Header,
    appFooter: Footer,
    contactMe
  },
  computed: {
    contactMeDialog() {
      return this.$store.state.contactMeDialog;
    }
  }
};
</script>
<style>
* {
  box-sizing: border-box;
}
html {
  font-family: "Open Sans", "Calibri", sans-serif;
  background-color: var(--background-color);
  color: var(--text-color);
  transition: background-color 0.6s ease, color 0.6s ease;
  font-display: swap !important;
}
body {
  margin: 0;
  background-color: var(--background-color);
  color: var(--text-color);
  transition: background-color 0.6s ease, color 0.6s ease;
}
html.theme-dragging,
html.theme-dragging body {
  transition: background-color 60ms linear, color 220ms ease;
}

.portfolio {
  min-width: 0;
}
.float-animation {
  animation: float-slow 10s linear infinite;
}
.page-shield {
  background: rgba(0, 0, 0, 0.5);
  position: fixed;
  width: 100vw;
  top: 0;
  height: 100vh;
  z-index: 2;
  overflow: hidden;
}

@keyframes float-slow {
  0% {
    transform: translateY(0);
  }
  10% {
    transform: translateX(-6px);
  }
  20% {
    transform: translateY(-4px);
  }
  30% {
    transform: translateX(4px) translateY(2px);
  }
  40% {
    transform: translateX(-2px) translateY(6px);
  }
  50% {
    transform: translateX(2px) translateY(-2px);
  }
  60% {
    transform: translateX(+4px) translateY(-1px);
  }
  70% {
    transform: translateX(-4px);
  }
  80% {
    transform: translateX(+4px) translateY(+1px);
  }
  90% {
    transform: translateX(-4px) translateY(+2px);
  }
  100% {
    transform: translateX(+4px) translateY(-2px);
  }
}
.fade-enter-active {
  animation: fade-in 100ms ease-out forwards;
}
.fade-leave-active {
  animation: fade-out 100ms ease-out forwards;
}
@keyframes fade-in {
  from {
    opacity: 0;
  }
  to {
    opacity: 1;
  }
}
@keyframes fade-out {
  from {
    opacity: 1;
  }
  to {
    opacity: 0;
  }
}
</style>
