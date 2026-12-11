<template>
  <main>
    <intro-component/>
    <linkedin-component/>
    <technologies-component/>
    <github-component/>
  </main>
</template>

<script>
import introComponent from "./Home components/Intro";
import technologiesComponent from "./Home components/Technologies";
import linkedinComponent from "./Home components/Linkedin";
import githubComponent from "./Home components/Github/index";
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
main {
  --home-compact-gap: 0.625rem;
  margin-top: 7rem;
  margin-bottom: 4.6rem;
  max-width: 72rem;
  min-width: 25rem;
}

@media screen and (min-width: 550px) {
  main {
    position: relative;
    margin: 0 auto;
    margin-top: 7rem;
    margin-bottom: 3rem;
  }
}
</style>

