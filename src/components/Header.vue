<template>
  <header ref="header" class="portfolio-header">
    <div class="portfolio-header__inner">
      <a
        class="portfolio-brand"
        :class="{ 'portfolio-brand--with-portrait': !isHome || showPortrait }"
        :href="sectionHref('about')"
        @click="closeContact"
      >
        <span class="portfolio-brand__portrait">
          <img :src="portraitUrl" alt="" width="35" height="35" decoding="async">
        </span>
        <span class="portfolio-brand__name">{{ name }}</span>
      </a>
      <nav class="portfolio-nav" aria-label="Portfolio">
        <div class="portfolio-nav__sections">
          <a
            v-for="section in sections"
            :key="section.id"
            :href="sectionHref(section.id)"
            :aria-label="section.label"
            :aria-current="isHome && activeSection === section.id ? 'location' : undefined"
            :title="section.label"
            @click="closeContact"
          >
            <svg viewBox="0 0 24 24" aria-hidden="true">
              <path :d="section.icon" />
            </svg>
            <span class="portfolio-nav__label" aria-hidden="true">{{ section.label }}</span>
          </a>
        </div>
        <div class="portfolio-nav__external">
          <a href="https://medium.gaurav.dev" target="_blank" rel="noopener noreferrer" aria-label="Medium (opens in a new tab)" title="Medium">
            <svg class="medium-icon" viewBox="0 0 24 24" aria-hidden="true">
              <circle cx="6.5" cy="12" r="5" />
              <ellipse cx="16" cy="12" rx="3" ry="5" />
              <ellipse cx="22" cy="12" rx="1.25" ry="4.5" />
            </svg>
            <span class="portfolio-nav__label" aria-hidden="true">Medium</span>
            <span class="external-arrow" aria-hidden="true">↗</span>
          </a>
          <a href="https://metamemelord.wordpress.com/" target="_blank" rel="noopener noreferrer" aria-label="WordPress (opens in a new tab)" title="WordPress">
            <span class="wordpress-icon" aria-hidden="true">W</span>
            <span class="portfolio-nav__label" aria-hidden="true">WordPress</span>
            <span class="external-arrow" aria-hidden="true">↗</span>
          </a>
        </div>
      </nav>
      <button class="portfolio-contact" type="button" aria-label="Contact me" title="Contact me" @click="$store.dispatch('setContactMeDialog', true)">
        <!-- Font Awesome Free 6.7.1 by Fonticons, Inc. — https://fontawesome.com/license/free (CC BY 4.0) -->
        <svg class="contact-envelope" viewBox="0 0 512 512" aria-hidden="true">
          <path d="M64 112c-8.8 0-16 7.2-16 16l0 22.1L220.5 291.7c20.7 17 50.4 17 71.1 0L464 150.1l0-22.1c0-8.8-7.2-16-16-16L64 112zM48 212.2L48 384c0 8.8 7.2 16 16 16l384 0c8.8 0 16-7.2 16-16l0-171.8L322 328.8c-38.4 31.5-93.7 31.5-132 0L48 212.2zM0 128C0 92.7 28.7 64 64 64l384 0c35.3 0 64 28.7 64 64l0 256c0 35.3-28.7 64-64 64L64 448c-35.3 0-64-28.7-64-64L0 128z" />
        </svg>
        <span class="portfolio-nav__label" aria-hidden="true">Contact me</span>
      </button>
    </div>
    <celestial-slider />
  </header>
</template>

<script>
import CelestialSlider from "./CelestialSlider.vue";

const sections = [
  { id: "about", label: "About", icon: "M20 21H4v-2a5 5 0 0 1 5-5h6a5 5 0 0 1 5 5z M16 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0Z" },
  { id: "experience", label: "Experience", icon: "M8 7V5a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2 M5 7h14a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2Z M3 13h18 m-9 0v2" },
  { id: "technologies", label: "Stack", icon: "m8 6-5 6 5 6m8-12 5 6-5 6m-2-15-4 18" },
  { id: "projects", label: "Projects", icon: "M21 18a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2h4l2 3h8a2 2 0 0 1 2 2z M3 10h18" }
];

export default {
  components: { CelestialSlider },
  data() {
    return { sections, activeSection: "about", showPortrait: false };
  },
  computed: {
    name() {
      return this.$store.state.profile?.name || "Gaurav Saini";
    },
    portraitUrl() {
      return this.$store.getters.portraitUrl;
    },
    isHome() {
      return this.$route.name === "home";
    }
  },
  watch: {
    "$route.fullPath"() {
      this.$nextTick(() => this.updateActiveSection());
    }
  },
  mounted() {
    window.addEventListener("scroll", this.scheduleUpdate, { passive: true });
    window.addEventListener("resize", this.scheduleUpdate, { passive: true });
    window.addEventListener("hashchange", this.updateActiveSection);
    this.updateActiveSection();
  },
  beforeUnmount() {
    window.removeEventListener("scroll", this.scheduleUpdate);
    window.removeEventListener("resize", this.scheduleUpdate);
    window.removeEventListener("hashchange", this.updateActiveSection);
    if (this.frameId) cancelAnimationFrame(this.frameId);
  },
  methods: {
    scheduleUpdate() {
      if (this.frameId) return;
      this.frameId = requestAnimationFrame(() => {
        this.frameId = 0;
        this.updateActiveSection();
      });
    },
    sectionHref(id) {
      return (this.isHome ? "" : "/") + "#" + id;
    },
    closeContact() {
      this.$store.dispatch("setContactMeDialog", false);
    },
    updateActiveSection() {
      if (!this.isHome || !this.$refs.header) return;
      const headerBottom = this.$refs.header.getBoundingClientRect().bottom;
      const introPortrait = document.querySelector(".main__intro-image");
      this.showPortrait = window.scrollY > 0 &&
        Boolean(introPortrait && introPortrait.getBoundingClientRect().bottom <= headerBottom);
      const remaining = document.documentElement.scrollHeight - window.innerHeight - window.scrollY;
      if (window.scrollY > 0 && remaining < 4) {
        const current = this.sections.find(({ id }) => window.location.hash === "#" + id);
        const bounds = current && document.getElementById(current.id)?.getBoundingClientRect();
        this.activeSection = bounds && bounds.bottom > headerBottom && bounds.top < window.innerHeight
          ? current.id
          : this.sections.at(-1).id;
        return;
      }
      const line = headerBottom + 96;
      const section = this.sections.findLast(({ id }) => {
        const target = document.getElementById(id);
        return target && target.getBoundingClientRect().top <= line;
      });
      this.activeSection = section?.id || "about";
    }
  }
};
</script>

<style>
:root {
  --portfolio-nav-offset: 7.25rem;
}

.portfolio-header {
  position: sticky;
  top: 0;
  z-index: 1000;
  background: rgb(19 23 30 / 97%);
  color: #f6f7f9;
  border-bottom: 1px solid #373d48;
  box-shadow: 0 4px 18px rgb(0 0 0 / 9%);
}

.portfolio-header__inner {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  grid-template-areas:
    "brand contact"
    "navigation navigation";
  align-items: center;
  gap: 0.35rem 0.75rem;
  max-width: 72rem;
  margin-inline: auto;
  padding: 0.55rem 0.9rem 0.8rem;
}

.portfolio-brand {
  grid-area: brand;
  display: inline-flex;
  align-items: center;
  min-width: 0;
  color: #f6f7f9;
  font-weight: 700;
  text-decoration: none;
}

.portfolio-brand__portrait {
  --portrait-feather: 0.8rem;
  flex: none;
  width: 0;
  overflow: hidden;
  mask-image: linear-gradient(
    to right,
    transparent,
    #000 min(var(--portrait-feather), 40%),
    #000 max(calc(100% - var(--portrait-feather)), 60%),
    transparent
  );
  mask-position: center;
  mask-repeat: no-repeat;
  mask-size: 100% 100%;
  transition: width 220ms ease-in-out, margin-inline-end 220ms ease-in-out, mask-size 220ms linear;
}

.portfolio-brand__portrait img {
  display: block;
  width: 2.2rem;
  height: 2.2rem;
  border-radius: 50%;
  object-fit: cover;
  opacity: 0;
  transform: translateX(-100%);
  transition: transform 220ms ease-in-out, opacity 220ms ease-in-out;
}

.portfolio-brand--with-portrait .portfolio-brand__portrait {
  width: 2.2rem;
  margin-inline-end: 0.65rem;
  mask-size: calc(100% + 2 * var(--portrait-feather)) 100%;
}

.portfolio-brand--with-portrait img {
  opacity: 1;
  transform: translateX(0);
}

@media (prefers-reduced-motion: reduce) {
  .portfolio-brand__portrait,
  .portfolio-brand__portrait img {
    transition: none;
  }
}

.portfolio-brand__name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.portfolio-nav {
  display: flex;
  grid-area: navigation;
  align-items: center;
  gap: 0.4rem;
}

.portfolio-nav__sections {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  flex: 4;
  gap: 0.18rem;
}

.portfolio-nav__external {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  flex: 2;
  gap: 0.18rem;
  border-inline-start: 1px solid #464d58;
  padding-inline-start: 0.4rem;
}

.portfolio-nav a {
  position: relative;
  display: grid;
  place-items: center;
  min-height: 2.75rem;
  border-radius: 0.55rem;
  color: #d9dde4;
  text-decoration: none;
  transition: color 150ms ease, background-color 150ms ease;
}

.portfolio-nav__label {
  display: none;
}

.portfolio-header svg {
  width: 1.3rem;
  height: 1.3rem;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.65;
  stroke-linecap: round;
  stroke-linejoin: round;
}

.portfolio-header :is(.medium-icon, .contact-envelope) {
  fill: currentColor;
  stroke: none;
}

.wordpress-icon {
  display: grid;
  place-items: center;
  width: 1.25rem;
  height: 1.25rem;
  border: 1px solid currentColor;
  border-radius: 50%;
  font: bold 0.9rem Georgia, serif;
}

.portfolio-nav a:hover,
.portfolio-nav a[aria-current="location"] {
  background: #2b313c;
  color: #ffc475;
}

.portfolio-nav__external a {
  color: #bfc7d2;
}

.external-arrow {
  position: absolute;
  top: 0.12rem;
  right: max(0.2rem, calc(50% - 1.25rem));
  color: #ffc475;
  font-size: 0.75rem;
  font-weight: 700;
}

.portfolio-contact {
  grid-area: contact;
  justify-self: end;
  display: grid;
  place-items: center;
  width: 2.75rem;
  height: 2.75rem;
  border: 0;
  background: transparent;
  color: #ffc475;
  cursor: pointer;
  transition: color 150ms ease;
}

.portfolio-contact:hover {
  color: #ffda9e;
}

.portfolio-header :is(a, button):focus-visible {
  outline: 2px solid #ffd097 !important;
  outline-offset: 2px;
}

@media (min-width: 900px) {
  :root {
    --portfolio-nav-offset: 5.5rem;
  }

  .portfolio-header__inner {
    grid-template-columns: minmax(0, 1fr) max-content minmax(0, 1fr);
    grid-template-areas: "brand navigation contact";
    gap: clamp(0.65rem, 1.2vw, 1.5rem);
    min-height: 4.25rem;
    padding: 0.65rem clamp(0.8rem, 1.4vw, 2rem);
  }

  .portfolio-nav {
    gap: 0.55rem;
  }

  .portfolio-nav__external {
    padding-inline-start: 0.55rem;
  }

  .portfolio-nav__sections,
  .portfolio-nav__external {
    display: flex;
  }

  .portfolio-nav a,
  .portfolio-contact {
    display: inline-flex;
    align-items: center;
    gap: 0.35rem;
    width: auto;
    padding-inline: 0.5rem;
  }

  .portfolio-nav__label {
    display: inline;
    font-size: 0.8125rem;
    font-weight: 600;
  }

  .portfolio-contact {
    padding-inline: 0.45rem;
  }

  .external-arrow {
    position: static;
  }
}
</style>
