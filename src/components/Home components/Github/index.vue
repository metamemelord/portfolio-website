<template>
  <div id="github" class="github">
    <div class="github__label">
      <a href="https://github.gaurav.dev" target="blank">
        <img
          src="../../../assets/Octocat.webp"
          alt="Github octocat"
          width="144"
          height="120"
          loading="lazy"
          decoding="async"
          v-infocus="'saturate-image float-animation'"
        >
      </a>
    </div>
    <div class="github__cards">
        <h1 id="repos">Repositories</h1>
        <project-card v-for="repo in repos" :key="repo.name" :cardData="repo"></project-card>
      <p v-if="!repos.length">No repositories available.</p>
    </div>
  </div>
</template>

<script>
import projectCard from "./ProjectCard.vue";
export default {
  components: { projectCard },
  computed: {
    repos() {
      return this.$store.state.pageData.repos || [];
    }
  }
};
</script>

<style>
.github {
  display: flex;
  flex-wrap: wrap;
  margin: 1rem;
  border-radius: 0.3rem;
  box-shadow: 0px 0px 4px 4px var(--shadow-color);
  transition: 0.2s all;
}

.github__label {
  width: 100%;
  display: flex;
  justify-content: center;
}

.github__label img {
  margin-top: 1.4rem;
  max-width: 9rem;
  filter: grayscale(100%);
  -webkit-filter: grayscale(100%);
  -moz-filter: grayscale(100%);
  -ms-filter: grayscale(100%);
  -o-filter: grayscale(100%);
  transition: all 5s;
}

.saturate-image {
  filter: grayscale(0) !important;
  -webkit-filter: grayscale(0) !important;
  -moz-filter: grayscale(0) !important;
  -ms-filter: grayscale(0) !important;
  -o-filter: grayscale(0) !important;
}

.github:hover {
  box-shadow: 0px 0px 3px 2px var(--shadow-color);
}

.github__cards {
  width: 100%;
  padding: 1rem;
  padding-block-start: var(--home-compact-gap);
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  text-align: center;
}

.github__cards h1 {
  display: block;
  width: 100%;
}

.github__cards #repos {
  margin-block-start: 0;
}

@media screen and (min-width: 550px) {
  .github {
    max-width: 70rem;
    margin: 1rem;
  }
}

@media screen and (min-width: 73rem) {
  .github {
    margin: 1rem auto;
  }
}
</style>
