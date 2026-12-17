<template>
  <div class="main__intro">
    <div class="main__intro-image-container">
      <img
        class="main__intro-image"
        :src="portraitUrl"
        :alt="profileName"
        width="320"
        height="320"
        fetchpriority="high"
        decoding="async"
      >
    </div>
    <div class="main__intro-content">
      <div class="main__typing" style="margin:0.5rem auto 0 auto">
        <div class="typed-element">
          <h1 v-once ref="typedHeading" class="typing" :aria-label="profileName">{{ profileName }}</h1>
        </div>
      </div>
      <div>
        <p>{{tagline}}</p>
        <div v-if="phoneNumber || location" class="main__intro-information">
          <span v-if="phoneNumber">
            <a :href="'tel:' + phoneNumber">
              <i class="fa fa-phone"></i>
              <span>{{phoneDisplay}}</span>
            </a>
          </span>
          <span v-if="location">
            <i class="fa fa-location-arrow"></i>
            <span>{{location}}</span>
          </span>
        </div>
        <div v-if="socials.length" class="main__intro-information main__intro-socials">
          <span v-for="social in socials" :key="social.id || social.url">
            <a
              :href="social.url"
              :aria-label="social.name || social.handle || social.url"
              target="_blank"
              rel="noopener noreferrer"
            >
              <img v-if="social.media_type === 'img' && social.src" :src="social.src" alt="" loading="lazy" decoding="async">
              <i v-else-if="social.css_class" :class="social.css_class" aria-hidden="true"></i>
              <span v-else>{{ social.name || social.handle || social.url }}</span>
            </a>
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  watch: {
    typedKeywords() {
      this.startTyping();
    }
  },
  computed: {
    socials() {
      return this.$store.state.pageData.socials || [];
    },
    profile() {
      return this.$store.state.profile || {};
    },
    dynamicContent() {
      return this.profile.dynamic_content || {};
    },
    profileName() {
      return this.profile.name || "Gaurav Saini";
    },
    location() {
      return this.profile.location;
    },
    phoneNumber() {
      return this.profile.phone_number;
    },
    phoneDisplay() {
      return this.dynamicContent.phone_display || this.phoneNumber;
    },
    tagline() {
      return this.profile.tagline || this.dynamicContent.tagline || "I learn things by doing.";
    },
    typedKeywords() {
      const keywords = this.dynamicContent["vue-typed-keywords"];
      const words = Array.isArray(keywords)
        ? keywords.filter(word => typeof word === "string" && word.trim())
        : [];
      return words.length ? words : [this.profileName];
    },
    portraitUrl() {
      return this.$store.getters.portraitUrl;
    }
  },
  mounted() {
    this.startTyping();
  },
  activated() {
    this.startTyping();
  },
  deactivated() {
    this.stopTyping();
  },
  beforeUnmount() {
    this.stopTyping();
  },
  methods: {
    stopTyping() {
      this.typingToken = (this.typingToken || 0) + 1;
      if (this.typing) {
        this.typing.destroy();
        this.typing = null;
      }
    },
    async startTyping() {
      const heading = this.$refs.typedHeading;
      if (!heading) return;
      this.stopTyping();
      const token = this.typingToken;
      heading.textContent = this.profileName;
      if (this.typedKeywords.length === 1 && this.typedKeywords[0] === this.profileName) return;
      const { default: Typed } = await import("typed.js");
      if (token !== this.typingToken || !heading.isConnected) return;
      this.typing = new Typed(heading, {
        strings: this.typedKeywords,
        startDelay: 1200,
        typeSpeed: 125,
        backSpeed: 25,
        cursorChar: "__",
        loop: this.typedKeywords.length > 1,
        contentType: null
      });
    }
  }
};
</script>

<style>
.main__intro {
  display: flex;
  align-items: center;
  flex-direction: column;
  justify-content: space-between;
  margin: 1rem;
  border-radius: 0.3rem;
  box-shadow: 0px 0px 4px 4px var(--shadow-color);
  transition: 0.2s all;
}

.main__intro:hover {
  box-shadow: 0px 0px 3px 2px var(--shadow-color);
}

.main__intro-image {
  margin: 2rem;
  margin-bottom: 0.5rem;
  width: auto;
  height: 40vmin;
  max-height: 20rem;
  min-height: 10rem;
  aspect-ratio: 1;
  border-radius: 50%;
}

.main__intro-content {
  display: flex;
  flex-flow: column;
  text-align: center;
  justify-content: space-around;
  padding: 1rem;
  flex-grow: 1;
}

.main__typing {
  min-height: 6rem;
}

.main__typing h1 {
  margin-top: 0;
  font-size: 3rem !important;
}

.main__typing .typed-element {
  display: flex;
  align-items: center;
}

.main__intro-content > div > p {
  margin-top: 0;
}

.main__intro-information {
  display: flex;
  justify-content: center;
  margin: 1rem;
}

.main__intro-information > span * {
  margin: 0.3rem;
  vertical-align: middle;
}

.main__intro-information a {
  color: inherit;
  text-decoration: none;
}

.main__intro-information i {
  color: var(--accent-color);
  font-size: 1.5rem;
  transition: 0.3s;
}

.main__intro-socials {
  flex-wrap: wrap;
}

.main__intro-socials img {
  width: 2rem;
  height: 2rem;
  object-fit: contain;
}

.main__intro-socials a:hover .fa-instagram,
.main__intro-socials a:focus .fa-instagram {
  color: #833AB4;
}

.main__intro-socials a:hover .fa-linkedin,
.main__intro-socials a:focus .fa-linkedin {
  color: #0A66C2;
}

.main__intro-socials a:hover .fa-whatsapp,
.main__intro-socials a:focus .fa-whatsapp {
  color: #28D146;
}

@media screen and (min-width: 550px) {
  .main__intro {
    flex-direction: row;
    max-width: 70rem;
    margin: 1rem;
  }
  .main__intro-image {
    margin: 2rem;
    margin-left: 5rem;
    height: 25vmin;
  }
  .main__intro-content h1 {
    margin-top: inherit;
  }
}

@media screen and (min-width: 73rem) {
  .main__intro {
    margin: 1rem auto;
  }
}
</style>
