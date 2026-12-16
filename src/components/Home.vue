<template>
  <main class="portfolio-home">
    <section id="about" aria-label="About"><intro-component /></section>
    <section id="experience" aria-label="Experience"><linkedin-component /></section>
    <section id="technologies" aria-label="Technology stack"><technologies-component /></section>
    <section id="projects" aria-label="Projects"><github-component /></section>
  </main>
</template>

<script>
import introComponent from "./Home components/Intro.vue";
import technologiesComponent from "./Home components/Technologies.vue";
import linkedinComponent from "./Home components/Linkedin.vue";
import githubComponent from "./Home components/Github/index.vue";
export default {
  components: {
    introComponent,
    technologiesComponent,
    linkedinComponent,
    githubComponent
  }
};
</script>

<style>
.portfolio-home {
  --home-compact-gap: 0.625rem;
  margin: 1.5rem auto 4.6rem;
  max-width: 72rem;
}

.portfolio-home > section {
  scroll-margin-top: var(--portfolio-nav-offset);
}

@media (prefers-reduced-motion: no-preference) {
  html {
    scroll-behavior: smooth;
  }
}
</style>

