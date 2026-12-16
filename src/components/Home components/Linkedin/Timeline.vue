<template>
  <div class="linkedin__timeline" v-if="experiences.length != 0">
    <h1>Experience</h1>
    <div class="linkedin__timeline-items">
      <div
        class="linkedin__timeline-item"
        v-for="(experience, idx) in experiences"
        :key="experience._id"
        :id="experience._id"
      >
        <div class="linkedin__timeline-point" :class="{'linkedin__timeline-point-current':idx==0}"></div>
        <div class="linkedin__timeline-item-content">
          <h2>{{experience.company}}</h2>
          <h3>{{experience.title}}</h3>
          <h4>{{experience.from_date}} - {{experience.to_date}}</h4>
          <ul
            v-if="experience.responsibilities && experience.responsibilities.length"
            class="linkedin__timeline-responsibilities"
          >
            <li v-for="(responsibility, index) in experience.responsibilities" :key="index">
              {{ responsibility }}
            </li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  data() {
    return {
      fallbackExperiences: [
        {
          _id: "5e0fbafc3fd85cc84aa6b7b7",
          company: "Zoomcar",
          title: "Software Engineer",
          from_date: "Nov, 2019",
          to_date: "Present"
        },
        {
          _id: "5e0fbae03fd85cc84aa6b7b6",
          company: "Philips",
          title: "Software Engineer I",
          from_date: "Jul, 2018",
          to_date: "Nov, 2019"
        },
        {
          _id: "5e0fbaba3fd85cc84aa6b7b5",
          company: "Philips",
          title: "Project Trainee",
          from_date: "Jan, 2018",
          to_date: "May, 2018"
        }
      ]
    };
  },
  computed: {
    experiences() {
      const experiences = this.$store.state.pageData.experiences;
      return experiences?.length ? experiences : this.fallbackExperiences;
    }
  }
};
</script>
<style>
.linkedin__timeline {
  text-align: center;
  width: 100%;
}

.linkedin__timeline > h1 {
  margin: 0 0 var(--linkedin-section-gap);
}

.linkedin__timeline-items {
  max-width: 52rem;
  margin-inline: auto;
  padding-inline-start: 1.5rem;
}

.linkedin__timeline-item {
  position: relative;
}

.linkedin__timeline-item + .linkedin__timeline-item {
  margin-top: 1rem;
}

.linkedin__timeline-item:not(:last-child)::before {
  content: "";
  position: absolute;
  top: 1.5rem;
  left: -1rem;
  width: 2px;
  height: calc(100% + 1rem);
  transform: translateX(-50%);
  background: #aaa;
}

.linkedin__timeline-point {
  position: absolute;
  z-index: 1;
  left: -1rem;
  top: 1.5rem;
  width: 0.75rem;
  height: 0.75rem;
  transform: translate(-50%, -50%);
  background: #aaa;
  border-radius: 50%;
}

.linkedin__timeline-point-current {
  background: var(--accent-color);
}

.linkedin__timeline-item-content {
  text-align: left;
  background: var(--background-color);
  background: color-mix(in srgb, var(--background-color), var(--text-color) 3%);
  border: 1px solid var(--shadow-color);
  border-radius: 0.5rem;
  padding: clamp(0.85rem, 2vw, 1.25rem);
}

.linkedin__timeline-item-content h2,
.linkedin__timeline-item-content h3,
.linkedin__timeline-item-content h4 {
  margin: 0;
}

.linkedin__timeline-item-content h3 {
  margin-top: 0.25rem;
}

.linkedin__timeline-item-content h4 {
  margin-top: 0.35rem;
  font-size: 0.9rem;
  font-weight: 400;
}

.linkedin__timeline-responsibilities {
  margin: var(--home-compact-gap) 0 0;
  padding-inline: 1.2rem;
  line-height: 1.55;
  text-wrap: pretty;
  overflow-wrap: anywhere;
}

.linkedin__timeline-responsibilities li + li {
  margin-top: 0.45rem;
}
</style>
