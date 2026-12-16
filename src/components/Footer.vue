<template>
  <footer class="page-footer">
    <span class="page-footer__item page-footer__text-technologies">
      Made with
      <span style="color: red">❤</span> using <b>Go</b> and <b>Vue.js</b>
    </span>
    <span class="page-footer__item page-footer__text-seperator">|</span>
    <span class="page-footer__item page-footer__text-copyright">© {{year}} <b>{{profileName}}</b></span>
  </footer>
</template>

<script>
export default {
  computed: {
    year() {
      return new Date(this.$store.state.renderedAt).getUTCFullYear();
    },
    profileName() {
      const profile = this.$store.state.profile;
      return (profile && profile.name) || "Gaurav Saini";
    }
  }
};
</script>

<style>
.page-footer {
  position: fixed;
  width: 100%;
  bottom: 0;
  display: flex;
  flex-flow: column;
  background: #000;
  justify-content: center;
  align-items: center;
  -webkit-touch-callout: none;
  -webkit-user-select: none;
  -khtml-user-select: none;
  -moz-user-select: none;
  -ms-user-select: none;
  user-select: none;
}

.page-footer__item {
  color: white;
  padding: 0.3rem;
}

.page-footer__text-seperator {
  display: none;
}

@media screen and (min-width: 550px) {
  .page-footer {
    flex-flow: row;
  }

  .page-footer__text-seperator {
    display: block;
  }
}
</style>
